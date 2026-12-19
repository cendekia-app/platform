package server_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
)

func TestOptionalBool(t *testing.T) {
	t.Parallel()
	var param server.OptionalBool
	for _, set := range []bool{true, false} {
		param.Receiver().SetBool(false)
		param.OnParamSet(set, nil)
		if param.IsSet != set || param.Value {
			t.Errorf("presence %t: got %+v", set, param)
		}
	}
	param.Receiver().SetBool(true)
	param.OnParamSet(true, nil)
	if !param.IsSet || !param.Value {
		t.Errorf("explicit true: got %+v", param)
	}
}
