package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/reilandeubank/grower/internal/auth"
	"github.com/reilandeubank/grower/internal/backup"
	"github.com/reilandeubank/grower/internal/buildinfo"
	"github.com/reilandeubank/grower/internal/config"
	"github.com/reilandeubank/grower/internal/media"
	"github.com/reilandeubank/grower/internal/mqtt"
	"github.com/reilandeubank/grower/internal/push"
	"github.com/reilandeubank/grower/internal/server"
	"github.com/reilandeubank/grower/internal/species"
	"github.com/reilandeubank/grower/web"
)

// maintainTimeout bounds the database upkeep on shutdown, so a stuck checkpoint can't
// hold up a container stop.
const maintainTimeout = 5 * time.Second

func cmdServe(args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if err := cfg.RequireBaseURL(); err != nil {
		return err
	}
	log := newLogger(cfg, os.Stderr)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	d, err := openMigrated(ctx, cfg)
	if err != nil {
		return err
	}
	defer d.Close()

	authSvc, err := auth.NewService(d, auth.Options{Log: log})
	if err != nil {
		return err
	}
	setupOpen, err := authSvc.PrepareSetup(ctx)
	if err != nil {
		return err
	}
	if setupOpen {
		log.Warn(fmt.Sprintf("No account yet. Open %s within %d minutes to create one, or restart grower to try again.", cfg.BaseURL, int(auth.SetupWindow.Minutes())))
	}

	keys, err := push.LoadKeys(cfg.DataDir)
	if err != nil {
		return err
	}
	pusher := &push.Sender{DB: d, Keys: keys, Subject: cfg.BaseURL.String(), Now: time.Now, Log: log}

	// The background runners stop with ctx and must finish before the database closes.
	backups := &backup.Runner{DB: d, DataDir: cfg.DataDir, Loc: cfg.Location, Now: time.Now, Log: log}
	digest := &push.Digest{DB: d, Sender: pusher, Now: time.Now, Log: log}
	sweeper := &media.Sweeper{Store: media.New(cfg.DataDir), PhotoIDs: d.Reader().ListPhotoIDs, Now: time.Now, Log: log}
	runs := []func(context.Context){backups.Run, digest.Run, sweeper.Run}
	// The Home Assistant MQTT publisher, only when a broker is configured; API writes
	// poke it to publish the change.
	var onChange func()
	if cfg.MQTT != nil {
		publisher := mqtt.NewPublisher(d, mqtt.NewTopics(cfg.MQTT.Topic, cfg.MQTT.DiscoveryPrefix), cfg.BaseURL.String(), buildinfo.Version, time.Now, log)
		runs = append(runs, func(ctx context.Context) { publisher.Run(ctx, cfg.MQTT) })
		onChange = publisher.Poke
	}
	var runners sync.WaitGroup
	for _, run := range runs {
		runners.Go(func() { run(ctx) })
	}
	defer func() {
		stop()
		runners.Wait()
		// ctx is cancelled by now; upkeep gets its own short deadline.
		upkeep, cancel := context.WithTimeout(context.Background(), maintainTimeout)
		defer cancel()
		backups.Maintain(upkeep)
	}()

	lookup := speciesLookup(cfg)
	var identify *species.PlantNet
	if cfg.PlantNetAPIKey != "" {
		identify = species.NewPlantNet(cfg.PlantNetAPIKey)
	}
	log.Info("starting grower", "version", buildinfo.Version, "data_dir", cfg.DataDir,
		"base_url", cfg.BaseURL.String(), "trusted_proxies", len(cfg.TrustedProxies), "species_providers", speciesSources(lookup), "plant_identification", identify != nil, "mqtt", cfg.MQTT != nil)
	h := server.New(server.Deps{Config: cfg, DB: d, Auth: authSvc, Push: pusher, Species: lookup, Identify: identify, SPA: web.FS(), Log: log, OnChange: onChange})
	return server.Run(ctx, cfg.Listen, h, log)
}

// speciesLookup enables each species provider whose credentials are configured.
func speciesLookup(cfg config.Config) *species.Lookup {
	var providers []species.Provider
	if cfg.OpenPlantbookClientID != "" {
		providers = append(providers, species.NewOpenPlantbook(cfg.OpenPlantbookClientID, cfg.OpenPlantbookClientSecret))
	}
	if cfg.PerenualAPIKey != "" {
		providers = append(providers, species.NewPerenual(cfg.PerenualAPIKey))
	}
	return species.NewLookup(time.Now, providers...)
}

// speciesSources names the enabled providers for the startup log (never their keys).
func speciesSources(l *species.Lookup) []string {
	out := []string{}
	for _, p := range l.Providers() {
		out = append(out, p.Source())
	}
	return out
}
