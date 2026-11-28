package test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_models_Unit(t *testing.T) {
	r := State{status: StatusOK, code: 0, delay: 0}

	require.Equal(t, StatusOK, r.Status())
	require.Equal(t, 0, r.Code())
	require.Nil(t, r.Error())
	require.Equal(t, "", r.Proxy())
	require.Equal(t, time.Duration(0), r.Delay())
}
