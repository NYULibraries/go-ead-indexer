package component

import (
	"slices"

	"github.com/lestrrat-go/libxml2/types"
	"github.com/nyulibraries/go-ead-indexer/pkg/ead/eadutil"
)

func (component *Component) setOnlineAccessPart(node types.Node) error {
	parts := &component.Parts

	xpathResult, err := node.Find(".//dao")
	if err != nil {
		return err
	}
	defer xpathResult.Free()

	daoNodes := xpathResult.NodeList()
	if len(daoNodes) == 0 {
		return nil
	}

	onlineAccessValues := []string{}

	for _, resultNode := range daoNodes {
		roleAttribute, err := resultNode.(types.Element).GetAttribute("xlink:role")
		if err != nil {
			if err.Error() == "attribute not found" {
				continue
			} else {
				return err
			}
		}

		role := roleAttribute.Value()
		roleValue, ok := eadutil.OnlineAccessRolesToFaceValues[role]
		if ok {
			onlineAccessValues = append(onlineAccessValues, roleValue)
		}
	}
	// Sort and deduplicate values
	slices.Sort(onlineAccessValues)
	parts.OnlineAccess.Values = slices.Compact(onlineAccessValues)

	return nil
}
