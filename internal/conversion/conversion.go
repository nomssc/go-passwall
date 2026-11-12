package converter

import (
	"passwallswitch/internal/pkg/go-openwrt/uci"
	"github.com/nomssc/go-passwall/internal/models"
)

type Conversion struct{}

func New() *Conversion {
	return &Conversion{}
}

func (c *Conversion) ToNodes(components []uci.Component, to *[]models.Node) error {
	if len(components) == 0 {
		return ErrForbidData
	}
	if to == nil || len(*to) != 0 {
		return ErrForbidDestination
	}

	for _, component := range components {
		node := &models.Node{}
		node.SetComponent(&component)

		*to = append(*to, *node)
	}

	return nil
}

func (c *Conversion) ToNode(component uci.Component, to *models.Node) error {
	if to == nil {
		return ErrForbidDestination
	}

	return to.SetComponent(&component)
}
