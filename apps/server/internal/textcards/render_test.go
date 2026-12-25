package textcards

import (
	"bytes"
	"image"
	"image/jpeg"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/go-text/typesetting/di"
	"github.com/stretchr/testify/require"
)

func TestRenderDrawsReadableTextAndKeepsDeterministicBytes(t *testing.T) {
	t.Parallel()
	style, err := Parse(map[string]any{"text_card": "always", "text_card_shadow": false})
	require.NoError(t, err)
	for _, text := range []string{"A new release.", "Olá, café!", "مرحبا بالعالم", "שלום עולם", "日本語の投稿", "发布新产品", "새 기능 안내", "Hello 👋 🌍"} {
		t.Run(text, func(t *testing.T) {
			images, err := Render(t.Context(), text, "instagram.feed", style, Identity{Name: "Founder", Handle: "founder"}, nil, 0)
			require.NoError(t, err)
			require.Len(t, images, 1)
			photo, err := jpeg.Decode(bytes.NewReader(images[0].JPEG))
			require.NoError(t, err)
			// This rectangle contains the body, below the identity and above the footer.
			ink := 0
			for y := 690; y < 770; y++ {
				for x := 136; x < 944; x++ {
					r, g, b, _ := photo.At(x, y).RGBA()
					if r < 16000 && g < 16000 && b < 16000 {
						ink++
					}
				}
			}
			require.Greater(t, ink, 100, "the body must contain visible glyphs")
			again, err := Render(t.Context(), text, "instagram.feed", style, Identity{Name: "Founder", Handle: "founder"}, nil, 0)
			require.NoError(t, err)
			require.Equal(t, images[0].JPEG, again[0].JPEG)
		})
	}
}

func TestFontsCoverTheLanguagesPeopleWriteIn(t *testing.T) {
	t.Parallel()
	faces, err := newFaces()
	require.NoError(t, err)
	for language, text := range map[string]string{
		"English": "A new release.", "Vietnamese": "Bản phát hành mới", "Russian": "Новый выпуск", "Greek": "Νέα έκδοση",
		"Arabic": "مرحبا بالعالم", "Hebrew": "שלום עולם", "Japanese": "新しいバージョンを公開しました。",
		"Korean": "새 버전을 출시했습니다. 뷁", "Simplified Chinese": "我们发布了新产品，欢迎试用！", "Traditional Chinese": "我們發佈了新產品，歡迎試用！",
	} {
		for _, char := range text {
			_, found := faces.ResolveFace(char).NominalGlyph(char)
			require.True(t, found, "%s: no glyph for %q", language, char)
		}
	}
}

// A letter that joins the next one is drawn in another form than when it stands alone.
func TestArabicLettersJoin(t *testing.T) {
	t.Parallel()
	faces, err := newFaces()
	require.NoError(t, err)
	for _, word := range []string{"نص", "يوم", "قهوة", "النافذة", "ديسمبر"} {
		letters := []rune(word)
		for _, run := range wrapText(word, faces, 64, 4000)[0].runs {
			for _, glyph := range run.Glyphs {
				letter := letters[glyph.TextIndex()]
				alone, _ := run.Face.NominalGlyph(letter)
				if strings.ContainsRune("نيق", letter) {
					require.NotEqual(t, alone, glyph.GlyphID, "%q in %q", letter, word)
				}
			}
		}
	}
}

// wordsFromLeft lists the words of a line as they stand on the card, the leftmost first.
func wordsFromLeft(body string, item line) []string {
	var seen []rune
	for _, run := range item.runs {
		part := slices.Clone([]rune(body)[run.Runes.Offset : run.Runes.Offset+run.Runes.Count])
		if run.Direction.Progression() == di.TowardTopLeft {
			slices.Reverse(part)
		}
		seen = append(seen, part...)
	}
	words := strings.Fields(string(seen))
	for i, word := range words {
		if paragraphDirection([]rune(word)) == di.DirectionRTL {
			letters := []rune(word)
			slices.Reverse(letters)
			words[i] = string(letters)
		}
	}
	return words
}

func TestLinesRunTheWayTheirParagraphIsRead(t *testing.T) {
	t.Parallel()
	faces, err := newFaces()
	require.NoError(t, err)
	for _, test := range []struct {
		body      string
		fromRight bool
		want      []string
	}{
		{"يوم 25 ديسمبر من 9:00 إلى 18:30.", true, []string{".18:30", "إلى", "9:00", "من", "ديسمبر", "25", "يوم"}},
		{"25 نوفمبر – 25 ديسمبر 2026", true, []string{"2026", "ديسمبر", "25", "–", "نوفمبر", "25"}},
		{"قهوة North Coffee جديدة", true, []string{"جديدة", "North", "Coffee", "قهوة"}},
		{"שלום 2026!", true, []string{"!2026", "שלום"}},
		{"Open from 9:00 يوم 25 ديسمبر only.", false, []string{"Open", "from", "9:00", "ديسمبر", "25", "يوم", "only."}},
	} {
		lines := wrapText(test.body, faces, 36, 4000)
		require.Len(t, lines, 1)
		require.Equal(t, test.fromRight, lines[0].rtl, test.body)
		require.Equal(t, test.want, wordsFromLeft(test.body, lines[0]), test.body)
	}
}

func TestArabicNameStandsBesideItsPicture(t *testing.T) {
	t.Parallel()
	images, err := Render(t.Context(), "Hello", "instagram.feed", DefaultStyle, Identity{Name: "مقهى"}, nil, 0)
	require.NoError(t, err)
	photo, err := jpeg.Decode(bytes.NewReader(images[0].JPEG))
	require.NoError(t, err)
	ink := 0
	for y := 535; y < 590; y++ {
		for x := 238; x < 380; x++ {
			if r, _, _, _ := photo.At(x, y).RGBA(); r < 16000 {
				ink++
			}
		}
	}
	require.Greater(t, ink, 50)
}

func TestInitialIsALetterOfTheName(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{"window seat": "W", "☕ Coffee": "C", "(new) shop": "N", " 7 Hills": "7", "مقهى": "م", "🎉": "🎉", " ": "?"} {
		require.Equal(t, want, initialOf(name), name)
	}
}

func TestInitialStandsInTheMiddleOfItsDisc(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"Ivy", "Window Seat", "مقهى"} {
		images, err := Render(t.Context(), "Hello", "instagram.feed", DefaultStyle, Identity{Name: name}, nil, 0)
		require.NoError(t, err)
		photo, err := jpeg.Decode(bytes.NewReader(images[0].JPEG))
		require.NoError(t, err)
		// The disc is (136, 539, 214, 617); the letter is the only dark ink on it.
		var ink image.Rectangle
		for y := 539; y < 617; y++ {
			for x := 136; x < 214; x++ {
				if r, _, _, _ := photo.At(x, y).RGBA(); r < 0x8000 {
					ink = ink.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		require.False(t, ink.Empty(), name)
		require.InDelta(t, 175, float64(ink.Min.X+ink.Max.X)/2, 3, "%s from the left, ink %v", name, ink)
		require.InDelta(t, 578, float64(ink.Min.Y+ink.Max.Y)/2, 3, "%s from the top, ink %v", name, ink)
	}
}

func TestAvatarPlaceholderFollowsCardColor(t *testing.T) {
	t.Parallel()
	defaultStyle, err := Parse(map[string]any{"text_card": "always", "text_card_shadow": false})
	require.NoError(t, err)
	redStyle, err := Parse(map[string]any{"text_card": "always", "text_card_shadow": false, "text_card_color": "#ff0000"})
	require.NoError(t, err)
	darkStyle, err := Parse(map[string]any{"text_card": "always", "text_card_shadow": false, "text_card_appearance": "dark"})
	require.NoError(t, err)

	sampleDisc := func(t *testing.T, style Style) [3]int {
		images, err := Render(t.Context(), "Hello", "instagram.feed", style, Identity{Name: "Founder", Handle: "founder"}, nil, 0)
		require.NoError(t, err)
		require.Len(t, images, 1)
		photo, err := jpeg.Decode(bytes.NewReader(images[0].JPEG))
		require.NoError(t, err)
		// Avatar rect is (136, top+54, 214, top+132); a short body makes cardHeight 380 and
		// top (1350-380)/2 = 485. The initial fills the centre (175, 578), the disc shows below it.
		r, g, b, _ := photo.At(175, 605).RGBA()
		return [3]int{int(r >> 8), int(g >> 8), int(b >> 8)}
	}
	near := func(got [3]int, want ...int) bool {
		const tolerance = 40
		for i := range got {
			diff := got[i] - want[i]
			if diff < 0 {
				diff = -diff
			}
			if diff > tolerance {
				return false
			}
		}
		return true
	}

	defaultDisc := sampleDisc(t, defaultStyle)
	require.True(t, near(defaultDisc, 0xc4, 0xb5, 0xfd), "default disc must stay near #c4b5fd, got %v", defaultDisc)
	redDisc := sampleDisc(t, redStyle)
	require.True(t, near(redDisc, 0xff, 0x00, 0x00), "red card disc must follow style.Color, got %v", redDisc)
	darkDisc := sampleDisc(t, darkStyle)
	require.True(t, near(darkDisc, 0xc4, 0xb5, 0xfd), "dark appearance must keep the authored color disc, got %v", darkDisc)
}

func TestAvatarPlaceholderPicksLegibleInitial(t *testing.T) {
	t.Parallel()
	// The placeholder keeps the brand indigo monogram on light discs and
	// switches to white on dark discs; this pins the documented choice.
	light, err := Parse(map[string]any{"text_card": "always"})
	require.NoError(t, err)
	disc, initial := avatarPlaceholderColors(light)
	require.Equal(t, parseColor("#c4b5fd"), disc)
	require.Equal(t, parseColor("#312e81"), initial)

	for _, settings := range []map[string]any{
		{"text_card": "always"},
		{"text_card": "always", "text_card_appearance": "dark"},
		{"text_card": "always", "text_card_color": "#ff0000"},
		{"text_card": "always", "text_card_color": "#ff0000", "text_card_appearance": "dark"},
		{"text_card": "always", "text_card_color": "#1e1e28", "text_card_appearance": "dark"},
	} {
		style, err := Parse(settings)
		require.NoError(t, err)
		disc, initial := avatarPlaceholderColors(style)
		require.GreaterOrEqual(t, contrastRatio(disc, initial), 3.0, "initial must stay legible on the disc for %v", settings)
	}
}

func testLuminance(r, g, b int) float64 {
	lin := func(c int) float64 {
		v := float64(c) / 255
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	// Independent WCAG relative luminance; deliberately not reusing the
	// renderer helper so the test is not circular.
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

func testContrast(a, b [3]int) float64 {
	la, lb := testLuminance(a[0], a[1], a[2]), testLuminance(b[0], b[1], b[2])
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func TestAvatarPlaceholderContrastsAgainstPaperInBothAppearances(t *testing.T) {
	t.Parallel()
	for _, appearance := range []string{"light", "dark"} {
		t.Run(appearance, func(t *testing.T) {
			style, err := Parse(map[string]any{"text_card": "always", "text_card_shadow": false, "text_card_appearance": appearance})
			require.NoError(t, err)
			images, err := Render(t.Context(), "Hello", "instagram.feed", style, Identity{Name: "Founder", Handle: "founder"}, nil, 0)
			require.NoError(t, err)
			require.Len(t, images, 1)
			photo, err := jpeg.Decode(bytes.NewReader(images[0].JPEG))
			require.NoError(t, err)
			at := func(x, y int) [3]int {
				r, g, b, _ := photo.At(x, y).RGBA()
				return [3]int{int(r >> 8), int(g >> 8), int(b >> 8)}
			}
			disc := at(175, 605)
			paper := at(950, 685)
			require.GreaterOrEqual(t, testContrast(disc, paper), 1.5, "disc %v must stay visible against paper %v", disc, paper)
			darkest := [3]int{255, 255, 255}
			darkestL := 2.0
			for y := 560; y < 600; y++ {
				for x := 155; x < 195; x++ {
					px := at(x, y)
					if l := testLuminance(px[0], px[1], px[2]); l < darkestL {
						darkestL, darkest = l, px
					}
				}
			}
			require.GreaterOrEqual(t, testContrast(darkest, disc), 3.0, "initial %v must stay legible on disc %v", darkest, disc)
		})
	}
}

func TestFooterStaysClearOfBodyText(t *testing.T) {
	t.Parallel()
	// A page filled with text used to put the footer arrow inside the descender
	// band of the last line. Measure the rendered gap instead of the constants
	// that produce it, so the layout can change without losing the guarantee.
	style, err := Parse(map[string]any{"text_card": "always", "text_card_shadow": false})
	require.NoError(t, err)
	body := strings.Repeat("Publishing should feel like writing, not filling in a form. ", 12) + "Done."
	images, err := Render(t.Context(), body, "instagram.feed", style, Identity{Name: "Founder", Handle: "founder"}, nil, 1)
	require.NoError(t, err)
	require.NotEmpty(t, images)
	photo, err := jpeg.Decode(bytes.NewReader(images[0].JPEG))
	require.NoError(t, err)

	luminance := func(x, y int) float64 {
		r, g, b, _ := photo.At(x, y).RGBA()
		return testLuminance(int(r>>8), int(g>>8), int(b>>8))
	}

	// The lowest dark pixel is the last line's descender; the muted arrow is
	// lighter than body ink, so it cannot be mistaken for text.
	textBottom := 0
	for y := 0; y < photo.Bounds().Dy(); y++ {
		for x := 136; x < 944; x++ {
			if luminance(x, y) < 0.12 {
				textBottom = y
				break
			}
		}
	}
	require.Greater(t, textBottom, 0, "the body must contain visible text")

	arrowTop := 0
	for y := textBottom + 5; y < photo.Bounds().Dy() && arrowTop == 0; y++ {
		for x := 896; x < 974; x++ {
			r, g, b, _ := photo.At(x, y).RGBA()
			if abs(int(r>>8)-0x6b) < 18 && abs(int(g>>8)-0x72) < 18 && abs(int(b>>8)-0x80) < 18 {
				arrowTop = y
				break
			}
		}
	}
	require.Greater(t, arrowTop, 0, "the card must draw its footer arrow")
	require.GreaterOrEqual(t, arrowTop-textBottom, 15, "footer arrow must not touch the last text line")
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func TestLayoutPaginatesWithoutDroppingTextAndBoundsWork(t *testing.T) {
	t.Parallel()
	body := strings.Repeat("We shipped a smaller, faster editor. ", 55)
	pages, err := Layout(body, "instagram.feed")
	require.NoError(t, err)
	require.Greater(t, len(pages), 1)
	characters := 0
	for _, page := range pages {
		for _, line := range page.lines {
			for _, run := range line.runs {
				characters += run.Runes.Count
			}
		}
	}
	require.Equal(t, len([]rune(strings.TrimSpace(body))), characters)
	_, err = Layout(strings.Repeat("x\n", 1000), "instagram.feed")
	require.ErrorContains(t, err, "more than 10 images")
	_, err = Layout(strings.Repeat("x", MaxCharacters+1), "instagram.feed")
	require.ErrorContains(t, err, "2200")
}

func TestRenderPreservesTextAcrossParagraphSeparators(t *testing.T) {
	t.Parallel()
	render := func(body string) []byte {
		t.Helper()
		images, err := Render(t.Context(), body, "instagram.feed", DefaultStyle, Identity{}, nil, 0)
		require.NoError(t, err)
		require.Len(t, images, 1)
		return images[0].JPEG
	}
	want := render("Olá\n\n日本語\nمرحبا\n🚀\none\ntwo\nthree\nfour")
	got := render("Olá\r\n\r\n日本語\u2029مرحبا\u0085🚀\rone\x1ctwo\x1dthree\x1efour")
	require.True(t, bytes.Equal(want, got), "each paragraph and blank line should render as with LF")
}

func TestLayoutCountsBlankLinesAtCarouselLimit(t *testing.T) {
	t.Parallel()
	// At the minimum size, feed cards fit 17 lines and stories fit 29.
	for profile, perPage := range map[string]int{"instagram.feed": 17, "instagram.story": 29} {
		body := "first" + strings.Repeat("\n", 10*perPage-1) + "last"
		pages, err := Layout(body, profile)
		require.NoError(t, err)
		require.Len(t, pages, 10)
		require.Len(t, pages[9].lines, perPage)
		require.NotEmpty(t, pages[9].lines[perPage-1].runs)
		_, err = Layout(body+"\noverflow", profile)
		require.ErrorContains(t, err, "more than 10 images")
	}
}

func TestEllipsizeLabelTruncatesClippedIdentity(t *testing.T) {
	t.Parallel()
	faces, err := newFaces()
	require.NoError(t, err)
	longName := "Alexandra Josephine Montgomery Rutherfordington the Third Esquire of the Long Names Society"
	truncated := ellipsizeLabel(longName, faces, 34, 690)
	require.True(t, strings.HasSuffix(truncated, "…"), "clipped name must end in an ellipsis, got %q", truncated)
	lines := wrapText(truncated, faces, 34, 690)
	require.Len(t, lines, 1, "truncated name must fit on one line")
	require.LessOrEqual(t, lines[0].width, 690)
	require.Equal(t, "Founder", ellipsizeLabel("Founder", faces, 34, 690), "short names must stay unchanged")
	longHandle := "@" + strings.Repeat("a", 120)
	truncatedHandle := ellipsizeLabel(longHandle, faces, 27, 690)
	require.True(t, strings.HasSuffix(truncatedHandle, "…"), "clipped handle must end in an ellipsis, got %q", truncatedHandle)
	handleLines := wrapText(truncatedHandle, faces, 27, 690)
	require.Len(t, handleLines, 1, "truncated handle must fit on one line")
	require.LessOrEqual(t, handleLines[0].width, 690)
}

func TestRenderEllipsizesLongIdentity(t *testing.T) {
	t.Parallel()
	style, err := Parse(map[string]any{"text_card": "always", "text_card_shadow": false})
	require.NoError(t, err)
	faces, err := newFaces()
	require.NoError(t, err)
	longName := "Alexandra Josephine Montgomery Rutherfordington the Third Esquire of the Long Names Society"
	clipped, err := Render(t.Context(), "Hello world", "instagram.feed", style, Identity{Name: longName, Handle: "founder"}, nil, 0)
	require.NoError(t, err)
	require.Len(t, clipped, 1)
	explicit, err := Render(t.Context(), "Hello world", "instagram.feed", style, Identity{Name: ellipsizeLabel(longName, faces, 34, 690), Handle: "founder"}, nil, 0)
	require.NoError(t, err)
	require.Len(t, explicit, 1)
	require.Equal(t, explicit[0].JPEG, clipped[0].JPEG, "the renderer must draw the ellipsized identity")
}

func TestSpaceAfterEmojiUsesTextFontWidth(t *testing.T) {
	t.Parallel()
	faces, err := newFaces()
	require.NoError(t, err)
	width := func(value string) int {
		lines := wrapText(value, faces, 64, 4000)
		require.Len(t, lines, 1)
		return lines[0].width
	}
	gap := width("🚀 b") - width("🚀b")
	// A Latin space at 64 px is about a quarter em. The emoji font's own
	// space is a full em and left a visible hole after every emoji.
	require.Greater(t, gap, 8)
	require.Less(t, gap, 32)
}
