# TTheme - Theme System Modernization

## Overview
The `TTheme` system represents a fundamental modernization of TVision's color management, replacing the original palette-based approach with a semantic, named color system. This Go-specific enhancement has no direct equivalent in the original C++ TVision.

## Key Components

### TTheme Structure
```go
type TTheme struct {
    Name        string
    Description string
    Colors      map[string]TColorAttr  // Semantic color mapping
    Chars       TThemeChars           // UI decoration characters
}
```

### Modernization Benefits

#### 1. Semantic Color Naming
- **Original**: Palette indices like `0x1F`, `0x3A`
- **Modernized**: Semantic names like `"window.frame.active"`, `"button.focused"`
- **Benefit**: Self-documenting code, easier theming, maintainable styling

#### 2. Hierarchical Color Organization
The theme system uses dot-notation for logical grouping:
- `window.*` - Window-related colors
- `menu.*` - Menu system colors
- `dialog.*` - Dialog-specific colors
- `button.*` - Button state colors
- `input.*` - Input field colors

#### 3. Comprehensive Character Set Management
```go
type TThemeChars struct {
    ScrollbarVertical   [5]rune    // Complete scrollbar character set
    ScrollbarHorizontal [5]rune
    WindowClose         string     // "[✕]" - complete button strings
    WindowZoom          string     // "[△]"
    FrameSingle         TFrameChars // Box drawing characters
    FrameDouble         TFrameChars
    // ... UI element characters
}
```

#### 4. Multiple Theme Support
- **Classic Theme**: Maintains original TVision color scheme using BIOS colors
- **Dark Theme**: Modern dark theme with RGB colors
- **Extensible**: Easy to add new themes

## Technical Enhancements Over Original TVision

### 1. Type Safety
- Original: Integer palette indices, prone to errors
- Modernized: Strongly typed theme keys and color attributes

### 2. Runtime Theme Switching
```go
SetTheme("Dark")        // Switch to dark theme
SetTheme("Classic")     // Switch to classic theme
```

### 3. Fallback System
```go
func (t *TTheme) GetColor(key string) TColorAttr {
    if attr, ok := t.Colors[key]; ok {
        return attr
    }
    // Return sensible default if theme key missing
    return NewColorAttr(NewColorDefault(), NewColorDefault(), 0)
}
```

### 4. Global Theme Management
- Theme registration system
- Current theme tracking
- Theme enumeration capabilities

## Implementation Highlights

### Classic Theme Preservation
The `CreateClassicTheme()` maintains pixel-perfect compatibility with original TVision:
- Window frames: Cyan background with black/white text
- Buttons: Green background with state-based foreground colors
- Menus: Light gray background with blue selection
- Desktop: Blue background with cyan pattern

### Extended Color Support
The dark theme demonstrates modern color capabilities:
- RGB color support: `NewColorRGB(255, 255, 255)`
- Enhanced contrast ratios
- Modern UI aesthetics

### Character Modernization
- Unicode support: `☑`, `☐`, `◉`, `○`
- Box drawing characters: `┌┐└┘─│`
- Complete button strings: `"[✕]"`, `"[△]"`

## Architectural Benefits

### 1. Separation of Concerns
- Colors separated from component logic
- Character definitions centralized
- Theme switching doesn't require component changes

### 2. Maintainability
- Easy to add new UI states
- Consistent color usage across components
- Simple theme customization

### 3. Extensibility
- Custom themes can be registered
- New semantic color keys easily added
- Character sets can be customized per theme

## Integration with Component System
Components use theme colors through semantic keys:
```go
// Instead of hardcoded palette index
attr := GetThemeColor(ThemeButtonFocused)
// Automatically gets correct color for current theme
```

## Modernization Impact
This theme system represents a major architectural improvement:
- **Maintainability**: Semantic names vs cryptic indices
- **Flexibility**: Runtime theme switching
- **Extensibility**: Easy custom theme creation
- **Consistency**: Centralized color management
- **Modern UX**: Support for contemporary color schemes

The theme system demonstrates how Go's type system and modern language features can significantly improve upon the original C++ design while maintaining full backward compatibility in appearance and behavior.