package checkout

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeRepositoryURL(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   string
		ssh     bool
		want    string
		wantErr string
	}{
		{
			name:    "fail when short form repository URL (v1) provided",
			input:   "owner1/repo1",
			wantErr: `invalid repository URL "owner1/repo1" provided, expects full clone URL`,
		},
		{
			name:  "identity",
			input: "https://github.com/owner1/repo1",
			want:  "https://github.com/owner1/repo1",
		},
		{
			name:  "preserve .git extension",
			input: "https://github.com/owner1/repo1.git",
			want:  "https://github.com/owner1/repo1.git",
		},
		{
			name:  "support custom port",
			input: "https://example.com:8443/owner1/repo1",
			want:  "https://example.com:8443/owner1/repo1",
		},
		{
			name:  "SSH URL",
			input: "git@github.com:mgoltzsche/podman-static.git",
			ssh:   true,
			want:  "ssh://git@github.com/mgoltzsche/podman-static.git",
		},
		{
			name:    "fail on SSH URL without ssh-key",
			input:   "git@github.com:mgoltzsche/podman-static.git",
			wantErr: "must also specify the ssh-key input when specifying an SSH URL as repository input",
		},
		{
			name:    "fail on HTTP URL with SSH key",
			input:   "https://github.com/owner1/repo1",
			ssh:     true,
			wantErr: "ssh-key input is not supported when provided an HTTP URL within the repository input",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeRepositoryURL(tc.input, tc.ssh)
			if tc.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.wantErr)
				return
			}

			require.Equal(t, tc.want, actual)
		})
	}
}

func Test_findEventContext(t *testing.T) {
	t.Setenv("CLOUDBEES_EVENT_PATH", filepath.Join("testdata", "event.json"))

	cfg := Config{}
	err := cfg.findEventContext()
	require.NoError(t, err)
	require.NotEmpty(t, cfg.eventContext)

	// validate some fields
	provider, _ := getStringFromMap(cfg.eventContext, "provider")
	require.Equal(t, "github", provider)

	ref, _ := getStringFromMap(cfg.eventContext, "ref")
	require.Equal(t, "refs/heads/main", ref)
}

func TestMergeCloneURL(t *testing.T) {
	// The merge binary only merges when its clone URL equals the event's repositoryUrl exactly. Bitbucket Cloud PR events
	// carry the URL with ".git", so a repository input without it silently skipped the merge.
	const eventURL = "https://bitbucket.org/acme/app.git"

	cfgFor := func(repository string, eventContext map[string]interface{}) *Config {
		cloneURL, err := normalizeRepositoryURL(repository, false)
		require.NoError(t, err)

		return &Config{Repository: repository, repositoryCloneURL: cloneURL, eventContext: eventContext}
	}
	event := map[string]interface{}{"repositoryUrl": eventURL}

	for _, tc := range []struct {
		name       string
		repository string
		event      map[string]interface{}
		want       string
	}{
		{name: "input without .git uses the event URL", repository: "https://bitbucket.org/acme/app", event: event, want: eventURL},
		{name: "input with .git uses the event URL", repository: eventURL, event: event, want: eventURL},
		{name: "other repository is left alone", repository: "https://bitbucket.org/acme/other", event: event, want: "https://bitbucket.org/acme/other"},
		{name: "no event context is left alone", repository: "https://bitbucket.org/acme/app", event: nil, want: "https://bitbucket.org/acme/app"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := cfgFor(tc.repository, tc.event)

			require.Equal(t, tc.want, cfg.mergeCloneURL(cfg.repositoryCloneURL))
		})
	}
}
