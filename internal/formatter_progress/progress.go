package formatter_progress

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	dump "coderaiser/indra/internal/formatter_dump"
	"coderaiser/indra/types"
)

const defaultMin = 0

var buffer strings.Builder

// Format is the progress formatter.
func Format(name string, _ []byte, places []types.Place, index, count, filesWithIssues, errorsCount int) string {
	result := dump.Format(name, nil, places, index, count, filesWithIssues, errorsCount)

	if !shouldShow(count) {
		return result
	}

	buffer.WriteString(result)
	str := fmt.Sprintf("\r%d%%", int(math.Round(float64(index+1)/float64(count)*100)))

	if index != count-1 {
		return str
	}

	all := buffer.String()
	buffer.Reset()
	return str + "\r" + all
}

// ShouldShow returns whether progress should be shown. Exported for testing.
func ShouldShow(count int) bool {
	min := defaultMin
	if v := os.Getenv("INDRA_PROGRESS_MIN"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			min = n
		}
	}
	return count > min
}

func shouldShow(count int) bool {
	return ShouldShow(count)
}
