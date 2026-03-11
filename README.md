# pkgscan

A CLI tool that classifies packages for robotic arm dispatch based on their dimensions and mass.

## Rules

- **Bulky**: volume (W x H x L) >= 1,000,000 cm³ or any dimension >= 150 cm
- **Heavy**: mass >= 20 kg

| Condition          | Stack      |
|--------------------|------------|
| Not bulky or heavy | `STANDARD` |
| Bulky or heavy     | `SPECIAL`  |
| Bulky and heavy    | `REJECTED` |

## Usage

Pass four space-separated values via stdin: `width height length mass`

```
echo "10 10 10 10" | ./pkgscan
STANDARD

echo "100 100 100 1" | ./pkgscan
SPECIAL

echo "100 100 100 21" | ./pkgscan
REJECTED
```

## Build

```
make build
```

## Test

```
make test
```

Requires Go 1.24+.
