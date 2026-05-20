package marg

import "testing"

func TestDetectMentionAt(t *testing.T) {
	cases := []struct {
		in        string
		wantOK    bool
		wantQuery string
	}{
		{"", false, ""},
		{"@", true, ""},
		{"@todo", true, "todo"},
		{"hi @t", true, "t"},
		{"hi @", true, ""},
		{"hi @todo more", false, ""},
		{"a@b.com", false, ""},
		{"hi\n@todo", true, "todo"},
		{"hi @todo\n", false, ""},
		{"@a@b", false, ""},
		{"  @x", true, "x"},
	}
	for _, tc := range cases {
		got, _, gotQuery := detectMentionAt(tc.in)
		if got != tc.wantOK || gotQuery != tc.wantQuery {
			t.Errorf("detectMentionAt(%q) = (%v, _, %q), want (%v, _, %q)",
				tc.in, got, gotQuery, tc.wantOK, tc.wantQuery)
		}
	}
}
