//go:build !cgo

package glados

import (
	"context"
	"fmt"
)

func Synthesize(_ context.Context, _, _, _, _ string, _ float64) ([]float32, int, error) {
	return nil, 0, fmt.Errorf("native English GLaDOS requires a build with CGO_ENABLED=1")
}
