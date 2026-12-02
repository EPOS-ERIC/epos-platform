package server

import (
	"context"
	"log/slog"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	sharedgrpc "github.com/EPOS-ERIC/epos-platform/packages/go/grpcserver"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/access"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/authz"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/categories"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/concepts"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/config"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/contactpoints"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/contactrequests"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/datasets"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/db"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/discovery"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/groups"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/grpcapi"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/metadataimport"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/metadatasync"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/notifications"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/organizations"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/softwareapplications"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/softwaresourcecodes"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/turtle"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/users"
	"google.golang.org/grpc"
)

const maxImportTurtleMessageSize = 10<<20 + 5

func Run(ctx context.Context, cfg config.Config, log *slog.Logger, db *db.PostgresDB) error {
	authorizer := authz.New(log, db.Authorization)
	notificationsSvc := notifications.New(log, db.Notifications, authorizer, cfg.BackofficeURL)
	usersSvc := users.New(log, db.Users, authorizer, notificationsSvc)
	importSvc := metadataimport.New(log, db.Imports, authorizer)
	turtler := turtle.New(log)
	groupsSvc := groups.New(log, db.Groups, authorizer)
	conceptsSvc := concepts.New(db.Concepts, authorizer)
	categoriesSvc := categories.New(log, db.Categories, authorizer)
	contactPointsSvc := contactpoints.New(log, db.ContactPoints, authorizer)
	accessSvc := access.New(log, db.Access, authorizer, notificationsSvc)
	organizationsSvc := organizations.New(log, db.Organizations, authorizer)
	datasetSvc := datasets.New(log, db.Datasets, authorizer, notificationsSvc)
	applicationSvc := softwareapplications.New(log, db.SoftwareApplications, authorizer, notificationsSvc)
	sourceCodeSvc := softwaresourcecodes.New(log, db.SoftwareSourceCodes, authorizer, notificationsSvc)
	contactRequestsSvc := contactrequests.New(db.ContactRequests, usersSvc)
	discoverySvc := discovery.New(log, db.Discovery, authorizer)

	return sharedgrpc.Run(ctx, sharedgrpc.Config{
		HealthCheck:  db.Ping,
		Address:      ":" + cfg.ServerPort,
		Logger:       log,
		Options:      []grpc.ServerOption{grpc.MaxRecvMsgSize(maxImportTurtleMessageSize)},
		Interceptors: []grpc.UnaryServerInterceptor{grpcapi.ActorTracingInterceptor()},
		ValidationError: func(info *grpc.UnaryServerInfo, err error) error {
			if appErr := grpcapi.ValidationAppError(info.FullMethod, err); appErr != nil {
				return appErr
			}
			return apperror.Wrap(apperror.CodeValidationFailed, "The request is invalid.", err)
		},
		Register: func(server *grpc.Server) {
			scientificmetadatav1.RegisterIdentityServiceServer(server, grpcapi.NewIdentity(usersSvc))
			scientificmetadatav1.RegisterUserServiceServer(server, grpcapi.NewUser(usersSvc))
			scientificmetadatav1.RegisterAuthorizationServiceServer(server, grpcapi.NewAuthorization(authorizer))
			scientificmetadatav1.RegisterImportServiceServer(server, grpcapi.NewImport(importSvc, turtler))
			scientificmetadatav1.RegisterGroupServiceServer(server, grpcapi.NewGroup(groupsSvc))
			scientificmetadatav1.RegisterConceptServiceServer(server, grpcapi.NewConcept(conceptsSvc))
			scientificmetadatav1.RegisterCategoryServiceServer(server, grpcapi.NewCategory(categoriesSvc))
			scientificmetadatav1.RegisterContactPointServiceServer(server, grpcapi.NewContactPoint(contactPointsSvc))
			scientificmetadatav1.RegisterContactRequestServiceServer(server, grpcapi.NewContactRequest(contactRequestsSvc))
			scientificmetadatav1.RegisterGroupAccessServiceServer(server, grpcapi.NewAccess(accessSvc))
			scientificmetadatav1.RegisterOrganizationServiceServer(server, grpcapi.NewOrganization(organizationsSvc))
			scientificmetadatav1.RegisterMetadataSyncServiceServer(server, grpcapi.NewMetadataSync(metadatasync.New(db)))
			scientificmetadatav1.RegisterResourceServiceServer(server, grpcapi.NewResource(datasetSvc, applicationSvc, sourceCodeSvc))
			scientificmetadatav1.RegisterDiscoveryServiceServer(server, grpcapi.NewDiscovery(discoverySvc))
			scientificmetadatav1.RegisterNotificationServiceServer(server, grpcapi.NewNotification(notificationsSvc))
		},
	})
}
