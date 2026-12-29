package pqx_test

import (
	"fmt"
	"io"
	"testing"

	"github.com/lib/pq"
	"github.com/powerman/check"

	"github.com/powerman/pqx"
)

type otherDriverError string

func (otherDriverError) Error() string      { return "other driver" }
func (e otherDriverError) SQLState() string { return string(e) }

func TestIsSerializationFailure(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	tests := []struct {
		err  error
		want bool
	}{
		{nil, false},
		{io.EOF, false},
		{&pq.Error{Code: "40P01"}, false},
		{&pq.Error{Code: "40001"}, true},
		{fmt.Errorf("wrapped: %w", &pq.Error{Code: "40001"}), true},
		{otherDriverError("40P01"), false},
		{otherDriverError("40001"), true},
	}
	for _, tc := range tests {
		t.Equal(pqx.IsSerializationFailure(tc.err), tc.want, tc.err)
	}
}
