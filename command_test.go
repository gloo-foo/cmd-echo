package command_test

import (
	"slices"
	"testing"

	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-echo"
)

func TestEcho(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []command.Text
		want []string
	}{
		{name: "E1 one argument", args: []command.Text{"hello"}, want: []string{"hello"}},
		{name: "E1 more arguments", args: []command.Text{"a", "b c", "", "d"}, want: []string{"a b c  d"}},
		{name: "E2 no argument", want: []string{""}},
		{name: "E2 newlines", args: []command.Text{"a\nb", "c\n"}, want: []string{"a", "b c", ""}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := command.Echo(tt.args...)
			for range 2 { // a source can run again
				lines, err := gloo.Collect(t.Context(), source.Stream(t.Context()))
				got := make([]string, len(lines))
				for i, line := range lines {
					got[i] = string(line)
				}
				if !slices.Equal(got, tt.want) || err != nil {
					t.Errorf("got %q, %v, want %q", got, err, tt.want)
				}
			}
		})
	}
}
