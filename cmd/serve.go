// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	tenantpb "github.com/canonical/identity-platform-api/v0/tenant"
	"github.com/kelseyhightower/envconfig"
	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"

	pb "github.com/canonical/hook-service/gen/hook/groups/v1"
	"github.com/canonical/hook-service/internal/authorization"
	"github.com/canonical/hook-service/internal/config"
	"github.com/canonical/hook-service/internal/db"
	"github.com/canonical/hook-service/internal/kafka"
	"github.com/canonical/hook-service/internal/kafka/sasl"
	"github.com/canonical/hook-service/internal/logging"
	"github.com/canonical/hook-service/internal/monitoring/prometheus"
	"github.com/canonical/hook-service/internal/openfga"
	"github.com/canonical/hook-service/internal/permissions"
	"github.com/canonical/hook-service/internal/pool"
	"github.com/canonical/hook-service/internal/storage"
	"github.com/canonical/hook-service/internal/tenants"
	"github.com/canonical/hook-service/internal/tracing"
	"github.com/canonical/hook-service/pkg/authentication"
	groups_api "github.com/canonical/hook-service/pkg/groups"
	"github.com/canonical/hook-service/pkg/web"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "serve starts the web server",
	Long:  `Launch the web application, list of environment variables is available in the readme`,
	Run: func(cmd *cobra.Command, args []string) {
		main()
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}

var errShutdownSignal = errors.New("shutdown signal received")

// The monitor handed to the permission publishers must expose SASL token and
// permission event metrics. Asserting both in the composition root turns a removed
// metric method into a build failure rather than silently degraded instrumentation.
var (
	_ sasl.TokenMetricsInterface = (*prometheus.Monitor)(nil)
	_ permissions.EventRecorder  = (*prometheus.Monitor)(nil)
)

// permissionsConfig maps the environment schema onto the transport-agnostic permission
// publisher's configuration.
func permissionsConfig(specs *config.EnvSpec, mode config.PublishingMode) *permissions.Config {
	cfg := &permissions.Config{
		Mode:        mode,
		ServiceName: specs.FederatedServiceName,
	}

	switch mode {
	case config.PublishingModePlatform:
		cfg.Kafka = &kafka.Config{
			Brokers:               specs.KafkaBrokerList(),
			ServiceName:           specs.FederatedServiceName,
			Topic:                 config.PermissionsTopic(specs.FederatedServiceName),
			AuthType:              kafka.AuthType(config.NormalizeKafkaAuthType(specs.KafkaAuthType)),
			OAuthTokenURL:         specs.KafkaOAuthTokenURL,
			OAuthClientID:         specs.KafkaOAuthClientID,
			OAuthClientSecret:     specs.KafkaOAuthClientSecret,
			OAuthScopes:           specs.KafkaOAuthScopes,
			OAuthAudience:         specs.KafkaOAuthAudience,
			OAuthCAFile:           specs.KafkaOAuthCAFile,
			TLSEnabled:            specs.KafkaTLSEnabled,
			TLSCAFile:             specs.KafkaTLSCAFile,
			TLSInsecureSkipVerify: specs.KafkaTLSInsecureSkipVerify,
		}
	case config.PublishingModeStandalone:
		cfg.Standalone = &permissions.StandaloneConfig{
			Address:      strings.TrimSpace(specs.AuthorizationServiceGRPCAddress),
			Timeout:      specs.AuthorizationServiceGRPCTimeout,
			Workers:      specs.AuthorizationServiceGRPCWorkers,
			TLSEnabled:   specs.AuthorizationServiceTLSEnabled,
			TLSCAFile:    strings.TrimSpace(specs.AuthorizationServiceTLSCAFile),
			TokenURL:     strings.TrimSpace(specs.ServiceTokenURL),
			ClientID:     strings.TrimSpace(specs.ServiceClientID),
			ClientSecret: specs.ServiceClientSecret,
			Scopes:       config.ParseScopes(specs.ServiceTokenScopes),
			TokenCAFile:  strings.TrimSpace(specs.ServiceTokenCAFile),
		}
	}

	return cfg
}

// logPublishingMode reports the active publishing mode and its target so an operator
// can confirm from the startup log which behaviour was selected.
func logPublishingMode(cfg *permissions.Config, logger logging.LoggerInterface) {
	switch cfg.Mode {
	case config.PublishingModePlatform:
		logger.Infof(
			"Running in %s mode: federated service %q, permission topic %q, brokers %v",
			cfg.Mode, cfg.Kafka.ServiceName, cfg.Kafka.Topic, cfg.Kafka.Brokers,
		)
	case config.PublishingModeStandalone:
		logger.Infof(
			"Running in %s mode: federated service %q, authorization-service %q, tls=%v, timeout=%s, workers=%d",
			cfg.Mode, cfg.ServiceName, cfg.Standalone.Address, cfg.Standalone.TLSEnabled, cfg.Standalone.Timeout, cfg.Standalone.Workers,
		)
	default:
		logger.Infof(
			"Running in %s mode: permission event publishing is disabled",
			cfg.Mode,
		)
	}
}

func serve() error {
	specs := new(config.EnvSpec)
	if err := envconfig.Process("", specs); err != nil {
		panic(fmt.Errorf("issues with environment sourcing: %s", err))
	}

	logger := logging.NewLogger(specs.LogLevel)
	logger.Debugf("env vars: %v", specs)
	defer logger.Sync()

	if err := config.Validate(specs); err != nil {
		return err
	}
	for _, warning := range config.Warnings(specs) {
		logger.Warnf("%s", warning)
	}

	monitor := prometheus.NewMonitor("hook-service", logger)
	tracer := tracing.NewTracer(tracing.NewConfig(specs.TracingEnabled, specs.OtelGRPCEndpoint, specs.OtelHTTPEndpoint, logger))

	dbConfig := db.Config{
		DSN:                       specs.DSN,
		MaxConns:                  specs.DBMaxConns,
		MinConns:                  specs.DBMinConns,
		MaxConnLifetime:           specs.DBMaxConnLifetime,
		MaxConnIdleTime:           specs.DBMaxConnIdleTime,
		TracingEnabled:            specs.TracingEnabled,
		ReplicaDSN:                specs.ReplicaDSN,
		ReplicaMaxConns:           specs.ReplicaDBMaxConns,
		ReplicaMinConns:           specs.ReplicaDBMinConns,
		ReplicaMaxConnLifetime:    specs.ReplicaDBMaxConnLifetime,
		ReplicaMaxConnIdleTime:    specs.ReplicaDBMaxConnIdleTime,
		MaxReplicaLagMs:           specs.MaxReplicaLagMs,
		ReplicaPoolSizeMultiplier: specs.ReplicaPoolSizeMultiplier,
	}
	dbClient, err := db.NewDBClient(dbConfig, tracer, monitor, logger)
	if err != nil {
		return fmt.Errorf("failed to create database client: %v", err)
	}
	defer dbClient.Close()
	s := storage.NewStorage(dbClient, tracer, monitor, logger)
	s.SetStreamTimeout(specs.StreamTimeout)

	var authorizer *authorization.Authorizer
	if specs.AuthorizationEnabled {
		ofga := openfga.NewClient(
			openfga.NewConfig(
				specs.OpenfgaApiScheme,
				specs.OpenfgaApiHost,
				specs.OpenfgaStoreId,
				specs.OpenfgaApiToken,
				specs.OpenfgaModelId,
				specs.Debug,
				tracer,
				monitor,
				logger,
			),
		)
		authorizer = authorization.NewAuthorizer(
			ofga,
			tracer,
			monitor,
			logger,
		)
		logger.Info("Authorization is enabled")
		if authorizer.ValidateModel(context.Background()) != nil {
			panic("Invalid authorization model provided")
		}
	} else {
		authorizer = authorization.NewAuthorizer(
			openfga.NewNoopClient(tracer, monitor, logger),
			tracer,
			monitor,
			logger,
		)
		logger.Info("Using noop authorizer")
	}

	var tenantValidator tenants.TenantValidatorInterface
	if specs.TenantServiceGRPCAddress != "" {
		tenantServiceConn, err := tenants.NewGRPCConn(specs.TenantServiceGRPCAddress, specs.TenantServiceTLSEnabled)
		if err != nil {
			return err
		}
		defer tenantServiceConn.Close()

		tenantValidator = tenants.NewClient(
			tenantpb.NewTenantServiceClient(tenantServiceConn),
			specs.TenantServiceGRPCTimeout,
			tracer,
			monitor,
			logger,
		)
		logger.Infof("Tenant validation enabled (tenant-service: %s, tls: %v, timeout: %s)", specs.TenantServiceGRPCAddress, specs.TenantServiceTLSEnabled, specs.TenantServiceGRPCTimeout)
	} else {
		tenantValidator = tenants.NewNoopValidator()
		logger.Info("Tenant validation disabled (no TENANT_SERVICE_GRPC_ADDRESS)")
	}

	var jwtVerifier authentication.TokenVerifierInterface
	if specs.AuthenticationEnabled {
		var allowedSubjects []string
		if specs.AuthenticationAllowedSubjects != "" {
			subjects := strings.Split(specs.AuthenticationAllowedSubjects, ",")
			for _, s := range subjects {
				trimmed := strings.TrimSpace(s)
				if trimmed != "" {
					allowedSubjects = append(allowedSubjects, trimmed)
				}
			}
		}

		var err error
		jwtVerifier, err = authentication.NewJWTAuthenticator(
			context.Background(),
			specs.AuthenticationIssuer,
			specs.AuthenticationJwksURL,
			allowedSubjects,
			specs.AuthenticationRequiredScope,
			tracer,
			monitor,
			logger,
		)
		if err != nil {
			return fmt.Errorf("failed to setup JWT authenticator: %v", err)
		}
	} else {
		logger.Info("JWT authentication is disabled")
		jwtVerifier = authentication.NewNoopVerifier()
	}

	publishingMode, err := specs.PublishingMode()
	if err != nil {
		return fmt.Errorf("failed to parse permissions publishing mode: %v", err)
	}
	permCfg := permissionsConfig(specs, publishingMode)
	logPublishingMode(permCfg, logger)

	publisherCtx, publisherCancel := context.WithCancel(context.Background())
	defer publisherCancel()

	publisher, err := permissions.NewPublisher(publisherCtx, permCfg, tracer, monitor, logger)
	if err != nil {
		return fmt.Errorf("failed to create permission publisher: %v", err)
	}
	defer func() {
		if err := publisher.Close(); err != nil {
			logger.Errorf("failed to close permission publisher: %v", err)
		}
	}()

	// Register worker pool defer after publisher so LIFO shutdown stops hook workers
	// before draining and closing the permission publisher.
	wpool := pool.NewWorkerPool(specs.HookMaxConcurrent, tracer, monitor, logger)
	defer wpool.Stop()

	router := web.NewRouter(
		specs.ApiToken,
		specs.AuthenticationEnabled,
		wpool,
		s,
		dbClient,
		authorizer,
		tenantValidator,
		jwtVerifier,
		publisher,
		publishingMode,
		tracer,
		monitor,
		logger,
	)

	groupService := groups_api.NewService(s, authorizer, publisher, tracer, monitor, logger)

	httpServer := &http.Server{
		Addr:         fmt.Sprintf("0.0.0.0:%v", specs.Port),
		WriteTimeout: time.Second * 60,
		ReadTimeout:  time.Second * 15,
		IdleTimeout:  time.Second * 60,
		Handler:      router,
	}

	grpcSrv := grpc.NewServer(
		grpc.MaxConcurrentStreams(specs.GRPCMaxConcurrentStreams),
		grpc.ChainUnaryInterceptor(
			db.UnaryReplicaRoutingInterceptor(),
		),
		grpc.ChainStreamInterceptor(
			authentication.NewGrpcInterceptor(jwtVerifier, tracer, monitor, logger).StreamAuthenticate(),
			db.StreamReplicaRoutingInterceptor(),
		),
	)
	mappingServer := groups_api.NewMappingGrpcServer(groupService, tracer, monitor, logger)
	pb.RegisterGroupsMappingServiceServer(grpcSrv, mappingServer)

	grpcLis, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%v", specs.GRPCPort))
	if err != nil {
		return fmt.Errorf("failed to listen on gRPC port %v: %v", specs.GRPCPort, err)
	}

	logger.Infof("Starting HTTP server on port %v", specs.Port)
	logger.Infof("Starting gRPC server on port %v", specs.GRPCPort)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	eg, ctx := errgroup.WithContext(context.Background())

	eg.Go(func() error {
		logger.Security().SystemStartup()

		errChan := make(chan error, 1)
		go func() {
			errChan <- httpServer.ListenAndServe()
		}()

		select {
		case err := <-errChan:
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				return fmt.Errorf("HTTP server error: %w", err)
			}
			return nil
		case <-ctx.Done():
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer shutdownCancel()
			if err := httpServer.Shutdown(shutdownCtx); err != nil {
				return fmt.Errorf("HTTP server shutdown error: %w", err)
			}
			return nil
		}
	})

	eg.Go(func() error {
		errChan := make(chan error, 1)
		go func() {
			errChan <- grpcSrv.Serve(grpcLis)
		}()

		select {
		case err := <-errChan:
			if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
				return fmt.Errorf("gRPC server error: %w", err)
			}
			return nil
		case <-ctx.Done():
			stopped := make(chan struct{})
			go func() {
				grpcSrv.GracefulStop()
				close(stopped)
			}()

			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer shutdownCancel()

			select {
			case <-stopped:
			case <-shutdownCtx.Done():
				grpcSrv.Stop()
			}
			return nil
		}
	})

	eg.Go(func() error {
		select {
		case <-sigCh:
			return errShutdownSignal
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	if err := eg.Wait(); err == nil || errors.Is(err, errShutdownSignal) {
		logger.Security().SystemShutdown()
		return nil
	}

	return err
}

func main() {
	if err := serve(); err != nil {
		fmt.Fprintf(os.Stderr, "Fatal error: %v\n", err)
		os.Exit(1)
	}
}
