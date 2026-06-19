# intelligence — Content Classifier

Package `intelligence` provides zero-dependency keyword-based semantic analysis
for Portuguese text — classify content into 27 categories, analyze tone
(intensity/euphoria/conflict), and filter stop words.

```go
class := intelligence.ClassifyDetailed("isso é muito profundo...")
// class.Primary == "Ontologia & Existência"
// class.Tone.Intensity == 0.3
```
