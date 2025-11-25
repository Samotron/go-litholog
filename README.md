# go-litholog

A Go library for parsing geological descriptions following the BS5930 standard. This is a pure Go recreation of the [litholog](https://github.com/samotron/litholog) Zig library, designed to be used as a library (not a CLI tool).

## Features

- **Fast, accurate parsing** of geological descriptions
- **BS 5930 compliant** parsing and output
- **Material classification** (soil vs rock)
- **Soil properties**: Consistency, density, primary and secondary constituents
- **Rock properties**: Strength, weathering grade, structure
- **Quantitative strength parameters** with confidence scoring
- **Intelligent spelling correction** for common typos
- **JSON input/output** support
- **Description generation** from structured data
- **Batch processing** capabilities
- **Comprehensive validation**

## Installation

```bash
go get github.com/samotron/go-litholog
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/samotron/go-litholog"
)

func main() {
    // Create a parser
    parser := litholog.NewParser()
    
    // Parse a description
    result, err := parser.Parse("Firm CLAY")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Material Type: %s\n", result.MaterialType)
    fmt.Printf("Consistency: %s\n", result.Consistency)
    fmt.Printf("Primary Soil Type: %s\n", result.PrimarySoilType)
    
    // Output strength parameters
    if result.StrengthParameters != nil {
        sp := result.StrengthParameters
        fmt.Printf("Strength: %.1f-%.1f %s\n", 
            sp.Range.LowerBound, 
            sp.Range.UpperBound,
            litholog.GetUnits(sp.ParameterType))
    }
}
```

## Usage Examples

### Parse Soil Descriptions

```go
parser := litholog.NewParser()

// Simple soil description
result, _ := parser.Parse("Firm CLAY")
// Material: soil, Consistency: firm, Type: CLAY
// Strength: 25-50 kPa (undrained shear strength)

// Complex soil with secondary constituents
result, _ := parser.Parse("Firm to stiff slightly sandy gravelly CLAY")
// Consistency: firm to stiff
// Secondary constituents: slightly sandy, slightly gravelly
```

### Parse Rock Descriptions

```go
// Simple rock description
result, _ := parser.Parse("Strong LIMESTONE")
// Material: rock, Strength: strong, Type: LIMESTONE
// UCS: 50-100 MPa

// Weathered rock with structure
result, _ := parser.Parse("Moderately strong slightly weathered jointed SANDSTONE")
// Strength: moderately strong
// Weathering: slightly weathered
// Structure: jointed
```

### Granular Soils

```go
result, _ := parser.Parse("Dense SAND")
// Material: soil, Density: dense, Type: SAND
// SPT N-value: 30-50 blows/300mm
```

### Spelling Correction

The library automatically corrects common typos:

```go
result, _ := parser.Parse("Firn CLAI")
// Automatically corrects to: "Firm CLAY"
// Corrections are tracked in result.SpellingCorrections
```

### JSON Output

```go
result, _ := parser.Parse("Firm CLAY")

// Convert to JSON
jsonStr, _ := result.ToJSON()
fmt.Println(jsonStr)
```

Output:
```json
{
  "raw_description": "Firm CLAY",
  "material_type": "soil",
  "consistency": "firm",
  "primary_soil_type": "CLAY",
  "strength_parameters": {
    "parameter_type": "undrained_shear_strength",
    "value_range": {
      "lower_bound": 25,
      "upper_bound": 50,
      "typical_value": 37
    },
    "confidence": 0.8
  },
  "confidence": 0.95,
  "is_valid": true
}
```

### Generate Descriptions

```go
generator := litholog.NewGenerator()

// Parse a description
result, _ := parser.Parse("Firm slightly sandy CLAY")

// Generate in different formats
standard := generator.Generate(result)
// Output: "firm slightly sandy CLAY"

concise := generator.GenerateConcise(result)
// Output: "firm CLAY"

verbose := generator.GenerateVerbose(result)
// Output: "firm slightly sandy CLAY (undrained_shear_strength: 25.0-50.0 kPa, typical: 37.0)"
```

### Batch Processing

```go
descriptions := []string{
    "Firm CLAY",
    "Dense SAND",
    "Strong LIMESTONE",
}

results, err := parser.ParseBatch(descriptions)
for _, result := range results {
    fmt.Printf("%s: %s\n", result.RawDescription, result.MaterialType)
}
```

## Supported Classifications

### Soil Types
- Clay, Silt, Sand, Gravel, Peat, Organic

### Consistency (for cohesive soils)
- Very soft, Soft, Firm, Stiff, Very stiff, Hard
- Ranges: Soft to firm, Firm to stiff, Stiff to very stiff

### Density (for granular soils)
- Very loose, Loose, Medium dense, Dense, Very dense

### Rock Types
- Limestone, Sandstone, Mudstone, Shale
- Granite, Basalt, Chalk, Dolomite
- Quartzite, Slate, Schist, Gneiss
- Marble, Conglomerate, Breccia

### Rock Strength
- Very weak, Weak, Moderately weak
- Moderately strong, Strong, Very strong
- Extremely strong

### Weathering Grade
- Fresh, Slightly weathered, Moderately weathered
- Highly weathered, Completely weathered

### Rock Structure
- Massive, Bedded, Jointed, Fractured
- Foliated, Laminated

## Strength Parameters

The library provides quantitative strength correlations:

| Material Type | Property | Parameter | Unit | Range |
|--------------|----------|-----------|------|-------|
| Cohesive Soil | Firm | Undrained Shear Strength (cu) | kPa | 25-50 |
| Granular Soil | Dense | SPT N-value | blows/300mm | 30-50 |
| Rock | Strong | UCS | MPa | 50-100 |

## API Reference

### Parser

```go
type Parser struct{}

// Create a new parser
func NewParser() *Parser

// Parse a single description
func (p *Parser) Parse(description string) (*SoilDescription, error)

// Parse multiple descriptions
func (p *Parser) ParseBatch(descriptions []string) ([]*SoilDescription, error)
```

### SoilDescription

```go
type SoilDescription struct {
    RawDescription          string
    MaterialType            MaterialType
    Consistency             *Consistency
    Density                 *Density
    PrimarySoilType         *SoilType
    RockStrength            *RockStrength
    WeatheringGrade         *WeatheringGrade
    RockStructure           *RockStructure
    PrimaryRockType         *RockType
    SecondaryConstituents   []SecondaryConstituent
    StrengthParameters      *StrengthParameters
    Confidence              float64
    IsValid                 bool
    ValidationErrors        []string
    SpellingCorrections     []SpellingCorrection
}

// Convert to JSON
func (s *SoilDescription) ToJSON() (string, error)
```

### Generator

```go
type Generator struct{}

// Create a new generator
func NewGenerator() *Generator

// Generate standard description
func (g *Generator) Generate(desc *SoilDescription) string

// Generate concise description (key properties only)
func (g *Generator) GenerateConcise(desc *SoilDescription) string

// Generate verbose description (with strength parameters)
func (g *Generator) GenerateVerbose(desc *SoilDescription) string

// Generate from JSON string
func (g *Generator) FromJSON(jsonStr string) (string, error)
```

## Validation

The library performs comprehensive validation:

- Checks for required fields (e.g., primary soil/rock type)
- Validates consistency/density match with soil type
- Ensures rock descriptions have strength classification
- Calculates confidence scores based on completeness
- Reports validation errors in the result

```go
result, _ := parser.Parse("CLAY")  // Missing consistency

fmt.Println(result.IsValid)  // false
fmt.Println(result.ValidationErrors)  // ["soil description missing consistency or density"]
fmt.Println(result.Confidence)  // Reduced confidence score
```

## Standards Compliance

This library implements parsing rules based on:

- **BS 5930:2015** - Code of practice for ground investigations
- **Eurocode 7** - Geotechnical design standards
- **Industry best practices** for geological description

## Performance

- Lightweight and fast parsing
- No external dependencies beyond Go standard library
- Suitable for processing large datasets
- Memory efficient

## Differences from Original Litholog

This is a **library-focused** implementation:

- **No CLI** - designed to be imported and used in Go applications
- **Pure Go** - no CGO or C dependencies
- **API-first design** - optimized for programmatic use
- **Simplified** - core parsing features without web UI, CSV processing, etc.

For CLI usage, CSV processing, and web interface, see the original [litholog](https://github.com/samotron/litholog) project.

## Testing

Run the test suite:

```bash
go test -v
```

Run the example:

```bash
cd examples
go run example.go
```

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## License

MIT License - see LICENSE file for details.

## Acknowledgments

- Original [litholog](https://github.com/samotron/litholog) Zig implementation
- BS 5930 standard for geological description formats
- Go community for excellent tooling

## Related Projects

- [litholog](https://github.com/samotron/litholog) - Original Zig implementation with CLI, web UI, and language bindings
- [litholog Python bindings](https://pypi.org/project/litholog/) - Python wrapper for the Zig library
