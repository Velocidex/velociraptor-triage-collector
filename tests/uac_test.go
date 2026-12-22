package testing

import (
	"testing"

	"github.com/Velocidex/velociraptor-triage-collector/api"
	"github.com/Velocidex/velociraptor-triage-collector/converters"
	"github.com/Velocidex/yaml/v2"
	"github.com/alecthomas/assert"
)

func TestUACPaths(t *testing.T) {
	config_obj := &api.Config{
		RegExToGlob: map[string]string{"%user_home%": "{/home/*,/root}"},
	}

	for _, tc := range []struct {
		name, rule string
		globs      []string
	}{
		{"several paths",
			`path: /var/cron /var/spool/cron`,
			[]string{"/var/cron", "/var/spool/cron"}},
		{"several paths with a name pattern",
			`path: /%user_home%/.config/vlc /%user_home%/snap/vlc
    name_pattern: ["*.conf", "*.ini"]`,
			[]string{
				"/{/home/*,/root}/.config/vlc/{*.conf,*.ini}",
				"/{/home/*,/root}/snap/vlc/{*.conf,*.ini}"}},
		{"quoted space",
			`path: /%user_home%/.config/"Microsoft Teams" /%user_home%/snap/teams`,
			[]string{
				"/{/home/*,/root}/.config/Microsoft Teams",
				"/{/home/*,/root}/snap/teams"}},
		{"escaped space",
			`path: /%user_home%/Drive /Library/Application\ Support/Google`,
			[]string{
				"/{/home/*,/root}/Drive",
				"/Library/Application Support/Google"}},
		{"bare space inside a path",
			`path: /%user_home%/Pictures/Photos Library.photoslibrary`,
			[]string{"/{/home/*,/root}/Pictures/Photos Library.photoslibrary"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := converters.UACConvert(config_obj, "test.yaml", []byte(`version: 1.0
artifacts:
  - description: Collect files.
    collector: file
    `+tc.rule+"\n"))
			assert.NoError(t, err)

			target := &api.TargetFile{}
			assert.NoError(t, yaml.Unmarshal(out, target))

			var globs []string
			for _, rule := range target.Rules {
				globs = append(globs, rule.Glob)
			}
			assert.Equal(t, tc.globs, globs)
		})
	}
}
