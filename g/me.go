package g

import (
	"github.com/seth-shi/go-v2ex/v3/model"
	"github.com/seth-shi/go-v2ex/v3/response"
)

var (
	Me = model.
		NewSafe(response.MeResult{}, nil)
)
