package journalcmd

import (
	"reflect"
	"testing"
)

func TestParseInstanceDeleteOption(t *testing.T) {
	for _, tc := range []struct {
		name    string
		command string
		target  string
		options []string
		ok      bool
		wantErr bool
	}{
		{
			name:    "space form",
			command: "ecctl acr instance delete cri-abc --site cn --delete-option default-oss-bucket --timeout 30m",
			target:  "cri-abc", options: []string{"default-oss-bucket"}, ok: true,
		},
		{
			name:    "equals form",
			command: "ecctl acr instance delete cri-abc --delete-option=default-oss-bucket --timeout 30m",
			target:  "cri-abc", options: []string{"default-oss-bucket"}, ok: true,
		},
		{
			name:    "no option",
			command: "ecctl acr instance delete cri-abc --site cn --timeout 30m",
			target:  "cri-abc", ok: true,
		},
		{
			name:    "repeated options",
			command: "ecctl acr instance delete cri-abc --delete-option default-oss-bucket --delete-option=other",
			target:  "cri-abc", options: []string{"default-oss-bucket", "other"}, ok: true,
		},
		{
			name:    "not instance delete",
			command: "ecctl acr repository delete crr-abc --instance cri-abc --force",
		},
		{
			name:    "oss call is not instance delete",
			command: "ecctl call oss DeleteBucket --Bucket cri-abc-registry --region cn-hangzhou",
		},
		{
			name:    "missing positional",
			command: "ecctl acr instance delete --site cn --delete-option default-oss-bucket",
			ok:      true, wantErr: true,
		},
		{
			name:    "option without value",
			command: "ecctl acr instance delete cri-abc --delete-option",
			ok:      true, wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target, options, ok, err := ParseInstanceDeleteOption(tc.command)
			if (err != nil) != tc.wantErr || ok != tc.ok || target != tc.target || !reflect.DeepEqual(options, tc.options) {
				t.Fatalf("got target=%q options=%v ok=%v err=%v", target, options, ok, err)
			}
		})
	}
}

func TestStripInstanceDeleteOption(t *testing.T) {
	for _, tc := range []struct {
		name    string
		command string
		option  string
		want    string
		changed bool
		wantErr bool
	}{
		{
			name:    "space form keeps timeout",
			command: "ecctl acr instance delete cri-abc --site cn --delete-option default-oss-bucket --timeout 30m",
			option:  "default-oss-bucket",
			want:    "ecctl acr instance delete cri-abc --site cn --timeout 30m",
			changed: true,
		},
		{
			name:    "equals form",
			command: "ecctl acr instance delete cri-abc --delete-option=default-oss-bucket --timeout 30m",
			option:  "default-oss-bucket",
			want:    "ecctl acr instance delete cri-abc --timeout 30m",
			changed: true,
		},
		{
			name:    "absent option is a no-op",
			command: "ecctl acr instance delete cri-abc --site cn --timeout 30m",
			option:  "default-oss-bucket",
			want:    "ecctl acr instance delete cri-abc --site cn --timeout 30m",
		},
		{
			name:    "unrelated option value preserved",
			command: "ecctl acr instance delete cri-abc --delete-option other --delete-option default-oss-bucket",
			option:  "default-oss-bucket",
			want:    "ecctl acr instance delete cri-abc --delete-option other",
			changed: true,
		},
		{
			name:    "dangling option is an error",
			command: "ecctl acr instance delete cri-abc --delete-option",
			option:  "default-oss-bucket",
			wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, changed, err := StripInstanceDeleteOption(tc.command, tc.option)
			if (err != nil) != tc.wantErr || changed != tc.changed || got != tc.want {
				t.Fatalf("got=%q changed=%v err=%v want=%q", got, changed, err, tc.want)
			}
			if err == nil && changed {
				if err := ValidateDelete(got); err != nil {
					t.Fatalf("stripped command is not replayable: %v", err)
				}
			}
		})
	}
}
