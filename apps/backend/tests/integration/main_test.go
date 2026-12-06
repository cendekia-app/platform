//go:build integration

// Package integration holds black-box tests that run backend packages against
// a real PostgreSQL. They use exported APIs and HTTP only, never a module's
// internal packages. One container serves the package; each test gets its own
// database.
package integration

import (
	"os"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }
