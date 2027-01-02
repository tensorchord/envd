// Copyright 2023 The envd Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v1

import (
	"slices"
	"strings"
	"testing"

	"github.com/moby/buildkit/client/llb"
	"github.com/moby/buildkit/solver/pb"

	"github.com/tensorchord/envd/pkg/lang/ir"
)

func TestCompileSystemPackagesNodeJSRuntimeDependency(t *testing.T) {
	for _, tc := range []struct {
		name         string
		dev          bool
		node         bool
		userPackages []string
		want         []string
	}{
		{name: "runtime with Node.js", node: true, want: []string{"libatomic1"}},
		{name: "runtime with user packages", node: true, userPackages: []string{"curl"}, want: []string{"curl", "libatomic1"}},
		{name: "runtime with explicit dependency", node: true, userPackages: []string{"libatomic1"}, want: []string{"libatomic1"}},
		{name: "runtime without Node.js", userPackages: []string{"curl"}, want: []string{"curl"}},
		{name: "development with Node.js", dev: true, node: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := generalGraph{Dev: tc.dev, SystemPackages: tc.userPackages}
			if tc.node {
				g.Languages = []ir.Language{{Name: "nodejs"}}
			}
			root := g.compileSystemPackages(llb.Scratch())
			def, err := root.Marshal(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			var packages []string
			for _, data := range def.Def {
				var op pb.Op
				if err := op.UnmarshalVT(data); err != nil {
					t.Fatal(err)
				}
				if exec := op.GetExec(); exec != nil {
					_, args, ok := strings.Cut(exec.Meta.Args[2], "apt-get install -y --no-install-recommends ")
					if !ok {
						t.Fatalf("unexpected command %q", exec.Meta.Args)
					}
					packages = append(packages, strings.Fields(args)...)
				}
			}
			if !slices.Equal(packages, tc.want) {
				t.Fatalf("APT packages = %v, want %v", packages, tc.want)
			}
		})
	}
}
