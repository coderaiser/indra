// Package formatter_frame wraps the codeframe formatter with a percent
package formatter_frame

import (
	"fmt"
	"math"
	"strings"

	codeframe "coderaiser/indra/internal/formatter_codeframe"
	"coderaiser/indra/types"
)

var buffer strings.Builder

func Format(name string, source []byte, places []types.Place, index, count, filesWithIssues, errorsCount int) string {
	buffer.WriteString(codeframe.Format(name, source, places, index, count, filesWithIssues, errorsCount))
	str := fmt.Sprintf("\r%d%%", int(math.Round(float64(index+1)/float64(count)*100)))

	if index != count-1 {
		return str
	}

	result := buffer.String()
	buffer.Reset()
	return str + "\r" + result
}
