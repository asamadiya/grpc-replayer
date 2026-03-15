package main

import "testing"

func fakeExists(paths ...string) func(string) bool {
	m := make(map[string]bool, len(paths))
	for _, path := range paths {
		m[path] = true
	}
	return func(path string) bool {
		return m[path]
	}
}

func TestResolveTakeoverInstallRootExplicit(t *testing.T) {
	root, err := resolveTakeoverInstallRoot("/custom/install", fakeExists("/custom/install"))
	if err != nil {
		t.Fatalf("expected explicit root to resolve, got error: %v", err)
	}
	if root != "/custom/install" {
		t.Fatalf("unexpected root: %s", root)
	}
}

func TestResolveTakeoverInstallRootFallsBackToKnownCandidates(t *testing.T) {
	known := takeoverInstallRootCandidates[1]
	root, err := resolveTakeoverInstallRoot("", fakeExists(known))
	if err != nil {
		t.Fatalf("expected fallback root, got error: %v", err)
	}
	if root != known {
		t.Fatalf("expected %s, got %s", known, root)
	}
}

func TestResolveTakeoverArtifactsSelectsDefaults(t *testing.T) {
	installRoot := "/install"
	exists := fakeExists(
		"/install/replay_2gb.bin",
		"/install/var/identity.cert",
		"/install/var/identity.key",
	)

	artifacts, err := resolveTakeoverArtifacts(installRoot, "", "", "", "", exists)
	if err != nil {
		t.Fatalf("expected defaults to resolve, got error: %v", err)
	}
	if artifacts.replayFile != "/install/replay_2gb.bin" {
		t.Fatalf("unexpected replay file: %s", artifacts.replayFile)
	}
	if artifacts.certFile != "/install/var/identity.cert" {
		t.Fatalf("unexpected cert file: %s", artifacts.certFile)
	}
	if artifacts.keyFile != "/install/var/identity.key" {
		t.Fatalf("unexpected key file: %s", artifacts.keyFile)
	}
}

func TestResolveTakeoverArtifactsHonorsOverrides(t *testing.T) {
	installRoot := "/install"
	exists := fakeExists(
		"/custom/replay.bin",
		"/custom/client.cert",
		"/custom/client.key",
	)

	artifacts, err := resolveTakeoverArtifacts(
		installRoot,
		"/custom/replay.bin",
		"/custom/client.cert",
		"/custom/client.key",
		"",
		exists,
	)
	if err != nil {
		t.Fatalf("expected overrides to resolve, got error: %v", err)
	}
	if artifacts.replayFile != "/custom/replay.bin" {
		t.Fatalf("unexpected replay file: %s", artifacts.replayFile)
	}
	if artifacts.certFile != "/custom/client.cert" {
		t.Fatalf("unexpected cert file: %s", artifacts.certFile)
	}
	if artifacts.keyFile != "/custom/client.key" {
		t.Fatalf("unexpected key file: %s", artifacts.keyFile)
	}
}

func TestResolveTakeoverArtifactsFailsWithoutReplayFile(t *testing.T) {
	installRoot := "/install"
	exists := fakeExists(
		"/install/var/identity.cert",
		"/install/var/identity.key",
	)

	_, err := resolveTakeoverArtifacts(installRoot, "", "", "", "", exists)
	if err == nil {
		t.Fatalf("expected missing replay file error")
	}
}

func TestNormalizeTargetArg(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		want      string
		shouldErr bool
	}{
		{name: "plain host port", in: "lva2-app000021.prod.linkedin.com:28826", want: "lva2-app000021.prod.linkedin.com:28826"},
		{name: "tuple paren", in: "(lva2-app000021.prod.linkedin.com,28826)", want: "lva2-app000021.prod.linkedin.com:28826"},
		{name: "tuple bracket quoted", in: "[\"lva2-app000021.prod.linkedin.com\", \"28826\"]", want: "lva2-app000021.prod.linkedin.com:28826"},
		{name: "wrapped hostport", in: "(lva2-app000021.prod.linkedin.com:28826)", want: "lva2-app000021.prod.linkedin.com:28826"},
		{name: "invalid tuple port", in: "(lva2-app000021.prod.linkedin.com,abc)", shouldErr: true},
		{name: "missing port", in: "lva2-app000021.prod.linkedin.com", shouldErr: true},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeTargetArg(tc.in)
			if tc.shouldErr {
				if err == nil {
					t.Fatalf("expected error, got success (%s)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("unexpected target: got=%q want=%q", got, tc.want)
			}
		})
	}
}
