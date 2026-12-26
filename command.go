// Package command provides echo, which outputs its arguments.
package command

import (
	"context"
	"strings"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// Text is one argument of [Echo].
type Text string

// Echo is a source of its arguments, as GNU echo is.
//
//   - E1: The output is the arguments with one space between two of them.
//   - E2: The output is cut into lines at its newlines. Without an argument it is one
//     empty line.
func Echo(args ...Text) gloo.Source[[]byte] {
	words := make([]string, len(args))
	for i, arg := range args {
		words[i] = string(arg)
	}
	return source(strings.Join(words, " ") + "\n")
}

// source is the text of one [Echo] call.
type source string

// Stream starts the lines of the text.
func (s source) Stream(ctx context.Context) gloo.Stream[[]byte] {
	return patterns.Lines().Execute(ctx, gloo.StreamOf([]byte(s)))
}
