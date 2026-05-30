# brformat - Brazilian Formatting Utilities

Package `brformat` (github.com/aleconstancio/thoth/go-libs/util/brformat) provides Brazilian-specific formatting utilities.

## Constants

- `DateShort` - `"02/01/2006"`
- `DateLong` - `"02 de January de 2006"`
- `DateTime` - `"02/01/2006 15:04:05"`
- `DateISO` - `"2006-01-02"`
- `TimeShort` - `"15:04"`

## Variables

- `CNJRegex` - Regex for matching Brazilian CNJ court case numbers
- `DaysOfWeek` - English to Portuguese day name mapping
- `Months` - English to Portuguese month name mapping

## Functions

- `ExtractCNJ(text string) string` - Extracts a CNJ number from text

## Usage

```go
import "github.com/aleconstancio/thoth/go-libs/util/brformat"

cnj := brformat.ExtractCNJ("Processo 0001234-56.2024.8.26.0100")
day := brformat.DaysOfWeek["Monday"] // "segunda-feira"
month := brformat.Months["January"]  // "janeiro"
```
