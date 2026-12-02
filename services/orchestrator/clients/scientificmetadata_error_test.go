package clients

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	apperrorgrpc "github.com/EPOS-ERIC/epos-platform/packages/go/apperror/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestWrapErrorPreservesSharedApplicationError(t *testing.T) {
	client := testScientificMetadataClient()
	transport := apperrorgrpc.ToStatus(apperror.Field("metadata.title", "Title must not be blank.", errors.New("private cause")))
	err := client.wrapError(context.Background(), "create resource", transport)
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %T, want *apperror.AppError", err)
	}
	if appErr.Code != apperror.CodeValidationFailed || appErr.Target != "metadata.title" {
		t.Fatalf("AppError = %+v", appErr)
	}
}

func TestWrapErrorDoesNotInferApplicationCodeFromGRPCStatus(t *testing.T) {
	client := testScientificMetadataClient()
	err := client.wrapError(context.Background(), "read resource", status.Error(codes.NotFound, "untrusted server text"))
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %T, want *apperror.AppError", err)
	}
	if appErr.Code != apperror.CodeInternal {
		t.Fatalf("AppError = %+v, want generic internal error", appErr)
	}
}

func TestWrapErrorMapsLocalTransportFailures(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code apperror.Code
	}{
		{name: "unavailable", err: status.Error(codes.Unavailable, "dial failed"), code: apperror.CodeUpstreamUnavailable},
		{name: "deadline", err: status.Error(codes.DeadlineExceeded, "deadline"), code: apperror.CodeUpstreamTimeout},
	}
	client := testScientificMetadataClient()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := client.wrapError(context.Background(), "operation", test.err)
			var appErr *apperror.AppError
			if !errors.As(err, &appErr) || appErr.Code != test.code {
				t.Fatalf("error = %v, want AppError code %q", err, test.code)
			}
		})
	}
}

func TestWrapErrorTreatsUnexpectedGRPCCancellationAsInternal(t *testing.T) {
	client := testScientificMetadataClient()
	err := client.wrapError(context.Background(), "operation", status.Error(codes.Canceled, "canceled"))
	if !apperror.IsCode(err, apperror.CodeInternal) {
		t.Fatalf("active-context gRPC cancellation error = %v, want internal", err)
	}
}

func testScientificMetadataClient() *ScientificMetadata {
	return &ScientificMetadata{log: slog.New(slog.NewTextHandler(io.Discard, nil))}
}
