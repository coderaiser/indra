//go:build ignore

package fixture

import (
	. "coderaiser/indra/operator"
	. "coderaiser/indra/types"
)

func fix() {
	helloPath.Replace(node)
}
