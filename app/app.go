package app

import (
	"fmt"
	"net/http"

	backuphandler "github.com/tacenva/tacpassd/feature/backup"

	tacenvaapp "github.com/tacenva/tacenva-core/app"
	"github.com/tacenva/tacenva-daemon/feature/environment"
	"github.com/tacenva/tacenva-daemon/feature/environmentrecord"
	"github.com/tacenva/tacenva-daemon/feature/service"
	tacpassapp "github.com/tacenva/tacpass-core/app"
	tacpassdapp "github.com/tacenva/tacpassd/app"
	tacvarsapp "github.com/tacenva/tacvars-core/app"

	"github.com/tacenva/tacenva-core/config"
	"github.com/tacenva/tacenva-daemon/mdns"
	"github.com/tacenva/tacenva-daemon/server"
	"github.com/tacenva/tacenva-daemon/vpn"

	"github.com/tacenva/tacpassd/feature/accesscontrol"
	"github.com/tacenva/tacpassd/feature/auth"
	"github.com/tacenva/tacpassd/feature/vault"
	"github.com/tacenva/tacpassd/middleware"
)

func Run(dev bool) error {
	cfg, err := config.LoadOrCreate(dev)
	if err != nil {
		return err
	}

	appDB, err := tacpassdapp.OpenSQLite(cfg.AppDBFilepath())
	if err != nil {
		return err
	}

	commands, err := tacpassdapp.ParseCommands()
	if err != nil {
		return err
	}

	if commands.Version {
		fmt.Println(Version)
		return nil
	}

	if err := tacpassdapp.ValidateCommands(commands); err != nil {
		return err
	}

	deps, err := tacpassdapp.Bootstrap(
		cfg,
		appDB,
		commands.CancelRestore,
	)
	if err != nil {
		return err
	}

	tacvarsservices := tacvarsapp.NewRemoteServices(
		appDB,
		deps.Tacenva,
	)

	if err := tacpassdapp.ExecuteCommand(cfg, deps, commands); err != nil {
		return err
	}

	return Serve(
		cfg,
		deps.Tacenva,
		deps.Tacpassd,
		tacvarsservices,
	)
}

func Serve(
	cfg *config.Config,
	tacenvaService *tacenvaapp.Services,
	tacpassService *tacpassapp.RemoteServices,
	tacvarsService *tacvarsapp.RemoteServices,
) error {
	authHandler := auth.NewHandler(
		tacenvaService.Auth,
		cfg,
	)

	accesscontrolHandler := accesscontrol.NewHandler(
		tacpassService.AccessControl,
		cfg,
	)

	vaultHandler := vault.NewHandler(
		tacpassService.Vault,
		tacpassService.VaultRecord,
		cfg,
	)

	serviceHandler := service.NewHandler(
		tacvarsService.Service,
		tacvarsService.EnvironmentKey,
		cfg,
	)

	environmentHandler := environment.NewHandler(
		tacvarsService.Environment,
		tacvarsService.EnvironmentValue,
		cfg,
	)

	environmentRecordHandler := environmentrecord.NewHandler(
		tacvarsService.EnvironmentValue,
		tacvarsService.EnvironmentKey,
		cfg,
	)

	authMiddleware := middleware.NewAuth(
		tacenvaService.Auth,
	)

	backupHandler := backuphandler.NewHandler(
		tacpassService.Backup,
		cfg,
	)

	router := server.NewRouter(
		authMiddleware,
		authHandler,
		accesscontrolHandler,
		vaultHandler,
		serviceHandler,
		environmentHandler,
		environmentRecordHandler,
		backupHandler,
	)

	var handler http.Handler = router.Mux

	handler = middleware.Debug(handler)

	if err := tacpassdapp.EnsureTLS(cfg); err != nil {
		return err
	}

	httpServer := server.New(
		fmt.Sprintf(
			"0.0.0.0:%d",
			cfg.Server.Port,
		),
		handler,
	)

	// LAN discovery.
	mdnsServer, err := mdns.Start(
		cfg.Server.Hostname,
		cfg.Server.Port,
	)
	if err != nil {
		return fmt.Errorf(
			"start mdns: %w",
			err,
		)
	}

	defer mdnsServer.Shutdown()

	fmt.Printf(
		"mDNS service started: %s.local:%d\n",
		cfg.Server.Hostname,
		cfg.Server.Port,
	)

	// VPN discovery.
	vpnServer, err := vpn.Start(
		"tun0",
		cfg.Server.Hostname,
		cfg.Server.Port,
	)
	if err != nil {
		fmt.Printf(
			"VPN discovery disabled: %v\n",
			err,
		)
	} else {
		defer vpnServer.Shutdown()

		fmt.Printf(
			"VPN discovery service started: tun0:%d\n",
			vpn.DiscoveryPort,
		)
	}

	return httpServer.Run(
		cfg.TLSCertPath(),
		cfg.TLSKeyPath(),
	)
}
