// Copyright 2023 The envd Authors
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

package buildkitutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/tensorchord/envd/pkg/util/fileutil"
)

func TestBuildkitWithRegistry(t *testing.T) {
	testCases := []struct {
		bc       BuildkitConfig
		expected string
	}{
		{
			BuildkitConfig{
				Registries: []Registry{
					{
						Name:    "registry.example.com",
						Ca:      "/etc/registry/ca.pem",
						Cert:    "/etc/registry/cert.pem",
						Key:     "/etc/registry/key.pem",
						UseHTTP: false,
						Mirror:  "https://mirror.example.com",
					},
				},
			},
			`
[registry]
  [registry."registry.example.com"]
    mirrors = ["https://mirror.example.com"]
    ca=["/etc/registry/registry.example.com_ca.pem"]
    [[registry."registry.example.com".keypair]]
      key="/etc/registry/registry.example.com_key.pem"
      cert="/etc/registry/registry.example.com_cert.pem"
`,
		},
		{
			BuildkitConfig{
				Registries: []Registry{
					{
						Name:    "registry.example.com",
						UseHTTP: true,
						Mirror:  "https://mirror.example.com",
					},
					{
						Name:   "docker.io",
						Mirror: "https://mirror.example.com",
					},
				},
			},
			`
[registry]
  [registry."registry.example.com"]
    http = true
    mirrors = ["https://mirror.example.com"]
  [registry."docker.io"]
    mirrors = ["https://mirror.example.com"]
`,
		},
		{
			BuildkitConfig{
				Registries: []Registry{},
			},
			`
[registry]
`,
		},
		{
			BuildkitConfig{
				Registries: []Registry{
					{
						Name:    "registry1.example.com",
						Ca:      "/etc/registry/ca1.pem",
						Cert:    "/etc/registry/cert1.pem",
						Key:     "/etc/registry/key1.pem",
						UseHTTP: true,
						Mirror:  "https://mirror.example.com",
					},
					{
						Name:   "registry2.example.com",
						Ca:     "/etc/registry/ca2.pem",
						Cert:   "/etc/registry/cert2.pem",
						Key:    "/etc/registry/key2.pem",
						Mirror: "https://mirror.example.com",
					},
				},
			},
			`
[registry]
  [registry."registry1.example.com"]
    http = true
    mirrors = ["https://mirror.example.com"]
    ca=["/etc/registry/registry1.example.com_ca.pem"]
    [[registry."registry1.example.com".keypair]]
      key="/etc/registry/registry1.example.com_key.pem"
      cert="/etc/registry/registry1.example.com_cert.pem"
  [registry."registry2.example.com"]
    mirrors = ["https://mirror.example.com"]
    ca=["/etc/registry/registry2.example.com_ca.pem"]
    [[registry."registry2.example.com".keypair]]
      key="/etc/registry/registry2.example.com_key.pem"
      cert="/etc/registry/registry2.example.com_cert.pem"
`,
		},
	}

	for _, tc := range testCases {
		config, err := tc.bc.String()
		assert.NoError(t, err)
		assert.Equal(t, strings.TrimSpace(tc.expected), strings.TrimSpace(config))
	}
}

func TestBuildkitConfigSave(t *testing.T) {
	oldConfigDir := fileutil.DefaultConfigDir
	t.Cleanup(func() {
		fileutil.DefaultConfigDir = oldConfigDir
	})

	testCases := []struct {
		name     string
		bc       BuildkitConfig
		existing string
		expected string
	}{
		{
			name:     "empty config keeps existing file",
			bc:       BuildkitConfig{},
			existing: "[worker.oci]\n  max-parallelism = 2\n",
			expected: "[worker.oci]\n  max-parallelism = 2\n",
		},
		{
			name:     "empty config creates missing file",
			bc:       BuildkitConfig{},
			expected: "[registry]\n",
		},
		{
			name: "explicit registry config overwrites existing file",
			bc: BuildkitConfig{
				Registries: []Registry{
					{
						Name:   "docker.io",
						Mirror: "https://mirror.example.com",
					},
				},
			},
			existing: "[worker.oci]\n  max-parallelism = 2\n",
			expected: `
[registry]
  [registry."docker.io"]
    mirrors = ["https://mirror.example.com"]
`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fileutil.DefaultConfigDir = t.TempDir()
			configPath := filepath.Join(fileutil.DefaultConfigDir, "buildkitd.toml")

			if tc.existing != "" {
				assert.NoError(t, os.WriteFile(configPath, []byte(tc.existing), 0644))
			}

			assert.NoError(t, tc.bc.Save())

			content, err := os.ReadFile(configPath)
			assert.NoError(t, err)
			assert.Equal(t, strings.TrimSpace(tc.expected), strings.TrimSpace(string(content)))
		})
	}
}
