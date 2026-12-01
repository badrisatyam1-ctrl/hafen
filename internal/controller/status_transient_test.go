package controller

import (
	"context"
	"fmt"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

func TestIsTransient(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "timeout", err: apierrors.NewTimeout("read", 1), want: true},
		{name: "too many requests", err: apierrors.NewTooManyRequests("busy", 1), want: true},
		{name: "internal", err: apierrors.NewInternalError(fmt.Errorf("backend")), want: true},
		{name: "service unavailable", err: apierrors.NewServiceUnavailable("offline"), want: true},
		{name: "deadline", err: context.DeadlineExceeded, want: true},
		{name: "wrapped", err: fmt.Errorf("retry: %w", apierrors.NewTooManyRequests("busy", 1)), want: true},
		{name: "validation", err: apierrors.NewInvalid("ModelDeployment", "name", nil), want: false},
		{name: "forbidden", err: apierrors.NewForbidden("models", "name", fmt.Errorf("denied")), want: false},
		{name: "not found", err: apierrors.NewNotFound("ModelDeployment", "name"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isTransient(tt.err); got != tt.want {
				t.Fatalf("isTransient(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}
