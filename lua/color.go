package ecslua

import (
	"fmt"
	"math"
	"strconv"

	lua "github.com/yuin/gopher-lua"

	"github.com/weakpixel/engine/god"
)

// Colors (schema format "color", a gfx.Color) are "#rrggbbaa" strings in
// files, but packed 0xRRGGBBAA integers in Go memory. Lua reads a color
// field as that integer, and takes an integer or a "#rrggbbaa" string
// ("#rrggbb" is opaque) when writing, so v.Sprite.Tint = 0xff8080ff and
// world.spawn{... Tint = 0xff8080ff} both work.

// isColor reports whether s describes a color.
func isColor(s *god.TypeSchema) bool { return s != nil && s.Format == god.FormatColor }

// colorToAny converts a Lua color (integer or string) to its JSON string
// form; nil stays nil (Validate reports it when the schema is not nullable).
func colorToAny(v lua.LValue) (any, error) {
	switch v := v.(type) {
	case *lua.LNilType:
		return nil, nil
	case lua.LString:
		return string(v), nil
	case lua.LNumber:
		f := float64(v)
		if f != math.Trunc(f) || f < 0 || f > math.MaxUint32 {
			return nil, fmt.Errorf("color %v is not a 0xRRGGBBAA integer", f)
		}
		return fmt.Sprintf("#%08x", uint32(f)), nil
	}
	return nil, fmt.Errorf("expected a color (0xRRGGBBAA or \"#rrggbbaa\"), got %s", v.Type())
}

// parseColor reads "#rrggbbaa", or "#rrggbb" for an opaque color, like
// gfx.ParseColor (this module imports only god from the engine).
func parseColor(s string) (uint32, error) {
	if len(s) != 7 && len(s) != 9 || s[0] != '#' {
		return 0, fmt.Errorf("color %q is not #rrggbbaa or #rrggbb", s)
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return 0, fmt.Errorf("color %q is not #rrggbbaa or #rrggbb", s)
	}
	if len(s) == 7 {
		v = v<<8 | 0xff
	}
	return uint32(v), nil
}
