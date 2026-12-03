package v1_13

import (
	"github.com/POSIdev-community/aiproj/model"
)

func ReadFromBytes(data []byte) (AIProj, error) {
	return model.ReadFromBytes[AIProj](data)
}
