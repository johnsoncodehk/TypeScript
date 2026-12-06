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
