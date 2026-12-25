package formatter_stream

import (
	dump "coderaiser/indra/internal/formatter_dump"
	"coderaiser/indra/types"
)

func Format(name string, source []byte, places []types.Place, index, count, filesWithIssues, errorsCount int) string {
	return dump.Format(name, source, places, index, count, filesWithIssues, errorsCount)
}
