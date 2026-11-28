package subscription

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// Test_Result_Unit tests the Result model accessors.
func Test_Result_Unit(t *testing.T) {
	err := errors.New("boom")
	ok := Result{subscription: "sub1", status: StatusOK, error: nil}
	require.Equal(t, "sub1", ok.Subscription())
	require.Equal(t, StatusOK, ok.Status())
	require.Nil(t, ok.Error())

	fail := Result{subscription: "sub2", status: StatusFailure, error: err}
	require.Equal(t, "sub2", fail.Subscription())
	require.Equal(t, StatusFailure, fail.Status())
	require.ErrorIs(t, fail.Error(), err)
}

// Test_Statuses_Unit tests the status constants.
func Test_Statuses_Unit(t *testing.T) {
	require.Equal(t, 0, StatusOK)
	require.Equal(t, 1, StatusFailure)
}
