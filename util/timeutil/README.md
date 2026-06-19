# timeutil - Brasilia Timezone Helpers

Package `timeutil` (github.com/aleconstancio/thoth/go-libs/util/timeutil) provides timezone helpers for Brasilia (America/Sao_Paulo).

## Variables

- `BrasiliaLocation` - The `*time.Location` for America/Sao_Paulo

## Functions

- `Now() time.Time` - Current time in Brasilia timezone
- `InBrasilia(t time.Time) time.Time` - Converts any time to Brasilia timezone
- `Today() string` - Today's date as `YYYY-MM-DD` in Brasilia
- `FormatTime(t time.Time) string` - Formats as `HH:MM`
- `FormatDate(t time.Time) string` - Formats as `DD/MM/YYYY`
- `FormatDateTime(t time.Time) string` - Formats as `DD/MM/YYYY HH:MM:SS`

## Usage

```go
import "github.com/aleconstancio/thoth/go-libs/util/timeutil"

now := timeutil.Now()
fmt.Println(timeutil.FormatDateTime(now)) // "29/05/2026 14:30:00"
```
