// Copyright (c) 2023-2026, Nubificus LTD
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContainerDirExists(t *testing.T) {
	t.Parallel()

	t.Run("missing directory", func(t *testing.T) {
		t.Parallel()
		assert.False(t, containerDirExists(t.TempDir(), "ctr"))
	})

	t.Run("existing directory", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		assert.NoError(t, os.Mkdir(filepath.Join(root, "ctr"), 0o700))
		assert.True(t, containerDirExists(root, "ctr"))
	})

	t.Run("directory without state file", func(t *testing.T) {
		t.Parallel()
		// A leftover directory stays urunc's to report or clean up.
		root := t.TempDir()
		assert.NoError(t, os.Mkdir(filepath.Join(root, "ctr"), 0o700))
		assert.True(t, containerDirExists(root, "ctr"))
	})

	t.Run("root is not a directory", func(t *testing.T) {
		t.Parallel()
		// ENOTDIR is not "does not exist", so urunc reports it.
		root := t.TempDir()
		file := filepath.Join(root, "file")
		assert.NoError(t, os.WriteFile(file, nil, 0o600))
		assert.True(t, containerDirExists(file, "ctr"))
	})
}
