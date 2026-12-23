package fontfile

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateAcceptsWholeFontFiles(t *testing.T) {
	t.Parallel()
	// The hmtx-transform file was derived from the other one with FontTools
	// 4.61.1, enabling glyf, loca and hmtx WOFF2 transforms. It exercises
	// omitted side bearings.
	for _, name := range []string{"roboto-latin-400-normal.woff2", "roboto-latin-400-hmtx-transform.woff2"} {
		content, err := os.ReadFile("testdata/" + name)
		require.NoError(t, err)
		require.NoError(t, Validate(content, "woff2"), name)
		sfnt, err := convertWOFF2ToSFNT(content)
		require.NoError(t, err, name)
		require.NoError(t, Validate(sfnt, "ttf"), name)
	}
}

func TestValidateRefusesDamagedFontFiles(t *testing.T) {
	t.Parallel()
	content, err := os.ReadFile("testdata/roboto-latin-400-normal.woff2")
	require.NoError(t, err)
	require.ErrorContains(t, Validate(content[:len(content)-64], "woff2"), "declared length")
	require.ErrorContains(t, Validate(append([]byte("wOFX"), content[4:]...), "woff2"), "not a WOFF2 file")
	require.Error(t, Validate(content, "ttf"))
	require.ErrorContains(t, Validate(content[:8], "woff2"), "size is invalid")
}
