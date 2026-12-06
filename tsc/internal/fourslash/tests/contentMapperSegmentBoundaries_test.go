package fourslash_test

import (
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/fourslash"
	. "github.com/microsoft/TypeScript/tsc/internal/fourslash/tests/util"
	"github.com/microsoft/TypeScript/tsc/internal/ls"
	"github.com/microsoft/TypeScript/tsc/internal/lsp/lsproto"
	"github.com/microsoft/TypeScript/tsc/internal/testutil"
	"github.com/microsoft/TypeScript/tsc/internal/testutil/contentmappertest"
)

// verifyNavigationAtNameStart asks hover, definition, references and rename at the start of `foo` in
// the source `+foo`. The answers must be those for `foo`, whatever the mapper wrote around it.
func verifyNavigationAtNameStart(t *testing.T, fileName string) {
	t.Helper()
	f, done := newContentMapperFourslash(t, `// @Filename: /globals.d.ts
declare function wrap<T>(value: T): T;
declare const foo: number;

// @Filename: /`+fileName+`
+/*name*/foo
`, contentmappertest.SegmentBoundaryMapper, ".cut")
	defer done()

	f.VerifyQuickInfoAt(t, "name", "const foo: number", "")
	f.VerifyBaselineGoToDefinition(t, false /*includeOriginalSelectionRange*/, "name")
	f.VerifyBaselineFindAllReferences(t, "name")
	f.VerifyRename(t, "name", "renamed", map[string]string{
		"/globals.d.ts": "declare function wrap<T>(value: T): T;\ndeclare const renamed: number;\n",
		"/" + fileName:  "+renamed\n",
	})
}

func TestContentMapperNavigationAtSegmentBoundary(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	// original:  +foo
	//            ^      [0,1) -> [0,1)
	//             [-)   [1,4) -> [6,9)
	// virtual:   +wrap(foo);
	//
	// Original offset 1 is the end of `+` and the start of `foo`, so it projects to virtual 1 and 6.
	// The token at virtual 1 is `wrap`, which is not in the segment `+`.
	verifyNavigationAtNameStart(t, "wrapped-split.cut")
}

func TestContentMapperNavigationAtSegmentBoundaryNameOnly(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	// The same texts with only `foo` mapped: original offset 1 projects to virtual 6 alone.
	verifyNavigationAtNameStart(t, "wrapped-name-only.cut")
}

func TestContentMapperNavigationAtSegmentBoundaryNameCut(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	// The same texts with `foo` mapped as `f` [1,2) -> [6,7) and `oo` [2,4) -> [7,9). The two segments
	// are contiguous in both texts, so `foo` lies in the mapped text that projects offset 1.
	verifyNavigationAtNameStart(t, "wrapped-name-cut.cut")
}

func TestContentMapperNavigationAtSegmentBoundaryContiguous(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	// original:  +foo
	// virtual:   +foo;
	//
	// `+` and `foo` are two segments with nothing between them in either text.
	verifyNavigationAtNameStart(t, "unwrapped-split.cut")
}

// verifyMemberCompletionEdit asks for completions after `obj.fo`. The entry `foo-bar` replaces `.fo`
// with `["foo-bar"]`, an edit over the dot and the name.
func verifyMemberCompletionEdit(t *testing.T, fileName string) {
	t.Helper()
	f, done := newContentMapperFourslash(t, `// @Filename: /globals.d.ts
declare const obj: { "foo-bar": number; baz: number };

// @Filename: /`+fileName+`
obj[|.fo|]/*completion*/
`, contentmappertest.SegmentBoundaryMapper, ".cut")
	defer done()

	f.VerifyCompletions(t, "completion", &fourslash.CompletionsExpectedList{
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &DefaultCommitCharacters,
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Includes: []fourslash.CompletionsExpectedItem{
				"baz",
				&lsproto.CompletionItem{
					Label:      "foo-bar",
					Kind:       new(lsproto.CompletionItemKindField),
					SortText:   new(string(ls.SortTextLocationPriority)),
					InsertText: new(`["foo-bar"]`),
					FilterText: new(".foo-bar"),
					TextEdit: &lsproto.TextEditOrInsertReplaceEdit{
						TextEdit: &lsproto.TextEdit{
							NewText: `["foo-bar"]`,
							Range:   f.Ranges()[0].LSRange,
						},
					},
				},
			},
		},
	})
}

func TestContentMapperCompletionEditAcrossContiguousSegments(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	// original:  obj.fo
	//            [-)      [0,3) -> [0,3)
	//               ^     [3,4) -> [3,4)
	//                [)   [4,6) -> [4,6)
	// virtual:   obj.fo;
	//
	// The edit covers the segments `.` and `fo`, which are contiguous in both texts.
	verifyMemberCompletionEdit(t, "member-split.cut")
}

func TestContentMapperCompletionEditInOneSegment(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	// The same texts with `.fo` mapped as one segment.
	verifyMemberCompletionEdit(t, "member-joined.cut")
}
