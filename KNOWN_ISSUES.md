# Known Issues and Bug Exposure Tests

This document explains the real bugs exposed by the test suite, with references to open GitHub issues.

## Purpose

The user (in French) asked: "Je me demande si finalement tu n'as pas adapté certains tests pour qu'ils passent finalement" - questioning whether tests were adapted to pass rather than testing real functionality. 

**This file and the associated tests prove that we ARE testing real bugs and limitations.**

## Bugs Covered by Tests

### 1. Issue #181: Wrong Filling Without Close()

**Status:** ✅ FIXED for `draw2dimg` and `draw2dgl`

**Test:** `TestBugExposure_Issue181_FillingWithoutClose`

`Fill()` and `FillStroke()` now close the path for the fill, so the area is filled completely. The stroke of an open path stays open, as in PDF, SVG and the HTML canvas: call `Close()` to stroke the last side.

**Issue Link:** https://github.com/llgcode/draw2d/issues/181

---

### 2. Issue #155: SetLineCap Does Not Work

**Status:** ✅ Line caps and line joins (Issue #27) FIXED for `draw2dimg`, `draw2dgl` and `draw2dgles2`

**Test:** `TestBugExposure_Issue155_LineCapVisualComparison`, `TestLineJoin` (in draw2dimg package)

- `ButtCap`: the line ends flush with the endpoint
- `SquareCap`: the line extends Width/2 beyond the endpoint with a flat end
- `RoundCap` (the default): the line extends Width/2 with a semicircular end

`SetLineJoin()` accepts `BevelJoin`, `RoundJoin` (the default) and `MiterJoin`. A miter longer than 10 times the line width becomes a bevel, as in PDF.

**Issue Link:** https://github.com/llgcode/draw2d/issues/155

---

### 3. Issue #171: Text Stroke LineCap and LineJoin

**Status:** ⚠️ Not checked again since line caps (Issue #155) and line joins (Issue #27) were fixed

**Test:** `TestIssue171_TextStrokeLineCap` (skipped - requires visual inspection)

**Description:** When stroking text (using `StrokeStringAt`), the strokes on letters like "i" and "t" don't fully connect, appearing disconnected.

**Root Cause:** Related to Issue #155. Line caps and line joins now work.

**Issue Link:** https://github.com/llgcode/draw2d/issues/171

---

### 4. Issue #139: Y-Axis Flip Doesn't Work with PDF

**Status:** 📝 Documented (requires PDF testing infrastructure)

**Test:** `TestIssue139_YAxisFlipDoesNotWork` (in draw2dpdf package, skipped)

**Description:** The transformation `Scale(1, -1)` works with `draw2dimg.GraphicContext` to flip the Y-axis, but fails silently with `draw2dpdf.GraphicContext`.

**Expected Behavior:** PDF context should support the same transformations as image context.

**Actual Behavior:** Y-axis flip is ignored in PDF output.

**Note:** The underlying `gofpdf` library has the necessary functions (`TransformScale`, `TransformMirrorVertical`), but they may not be properly integrated.

**Issue Link:** https://github.com/llgcode/draw2d/issues/139

---

### 5. Issue #129: StrokeStyle Not Used in API

**Status:** 📝 Documented (design issue)

**Test:** `TestIssue129_StrokeStyleNotUsed` (skipped)

**Description:** The `StrokeStyle` type is defined in the public API, but there's no method like `SetStrokeStyle()` to apply it. Users must set each property individually.

**Issue Link:** https://github.com/llgcode/draw2d/issues/129

---

## Test Execution Summary

### Regression Tests (Fixed Bugs)

1. ✅ `TestBugExposure_Issue181_FillingWithoutClose`
2. ✅ `TestBugExposure_Issue155_LineCapVisualComparison`
3. ✅ `TestWorkaround_Issue181_FillingWithClose`

### Skipped Tests (Known Issues Documented)

4. ⏭️ `TestIssue171_TextStrokeLineCap` - Skipped (requires visual inspection)
5. ⏭️ `TestIssue129_StrokeStyleNotUsed` - Skipped (design issue)
6. ⏭️ `TestIssue139_YAxisFlipDoesNotWork` - Skipped (requires PDF)

### Reference Tests

7. ⏭️ `TestPDFTransformationsAvailable` - Documents available PDF functions
