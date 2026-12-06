package contentmappertest

import (
	"context"
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/contentmapper"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/json"
	"github.com/microsoft/TypeScript/tsc/internal/spanmap"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

// segmentBoundaryHandler turns each file into fixed TypeScript chosen by its base name. Every rule maps
// the same kind of source with a different cut into verbatim segments, so a test can tell what depends
// on the text and what depends on where the mapper cut it.
type segmentBoundaryHandler struct{ noNotifications }

type segmentBoundaryRule struct {
	text     string
	segments []spanmap.Segment
}

func verbatimSegment(virtualStart, originalStart, length int) spanmap.Segment {
	return spanmap.Segment{
		VirtualStart:  core.TextPos(virtualStart),
		VirtualEnd:    core.TextPos(virtualStart + length),
		OriginalStart: core.TextPos(originalStart),
		OriginalEnd:   core.TextPos(originalStart + length),
		Kind:          spanmap.KindVerbatim,
		Features:      spanmap.FeatureAll,
	}
}

var segmentBoundaryRules = map[string]segmentBoundaryRule{
	// `+foo` becomes `+wrap(foo);`. `+` and `foo` are two segments; `wrap(` and `);` have no original.
	"wrapped-split.cut": {text: "+wrap(foo);\n", segments: []spanmap.Segment{verbatimSegment(0, 0, 1), verbatimSegment(6, 1, 3)}},
	// The same text with only `foo` mapped.
	"wrapped-name-only.cut": {text: "+wrap(foo);\n", segments: []spanmap.Segment{verbatimSegment(6, 1, 3)}},
	// The same text with `foo` cut into `f` and `oo`.
	"wrapped-name-cut.cut": {text: "+wrap(foo);\n", segments: []spanmap.Segment{verbatimSegment(0, 0, 1), verbatimSegment(6, 1, 1), verbatimSegment(7, 2, 2)}},
	// `+foo` becomes `+foo;`. `+` and `foo` are two segments with nothing between them.
	"unwrapped-split.cut": {text: "+foo;\n", segments: []spanmap.Segment{verbatimSegment(0, 0, 1), verbatimSegment(1, 1, 3)}},
	// `obj.fo` becomes `obj.fo;`. `obj`, `.` and `fo` are three segments.
	"member-split.cut": {text: "obj.fo;\n", segments: []spanmap.Segment{verbatimSegment(0, 0, 3), verbatimSegment(3, 3, 1), verbatimSegment(4, 4, 2)}},
	// The same text with `.fo` as one segment.
	"member-joined.cut": {text: "obj.fo;\n", segments: []spanmap.Segment{verbatimSegment(0, 0, 3), verbatimSegment(3, 3, 3)}},
}

func (segmentBoundaryHandler) HandleRequest(ctx context.Context, method string, params json.Value) (any, error) {
	switch method {
	case contentmapper.MethodInitialize:
		return initializeResult("mapper"), nil
	case contentmapper.MethodTransform:
		var p contentmapper.TransformParams
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, err
		}
		rule, ok := segmentBoundaryRules[tspath.GetBaseFileName(p.FileName)]
		if !ok {
			return nil, fmt.Errorf("contentmappertest: no segment boundary rule for %q", p.FileName)
		}
		return contentmapper.TransformResult{Text: rule.text, Extension: ".ts", Mappings: spanmap.New(rule.segments).Tuples()}, nil
	default:
		return nil, fmt.Errorf("contentmappertest: unexpected method %q", method)
	}
}
