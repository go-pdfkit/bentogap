package main

// acrobatSource is what the denominator line says the Acrobat table was read from.
const acrobatSource = "Adobe Acrobat Pro's product pages"

// An acrobatTool is one row of the Acrobat Pro parity table: a tool row, plus
// the BentoPDF rows (by name, in tools.go) that answer the same question.
//
// ⛔ THE LINK IS CHECKED, NOT TRUSTED. A row that names a BentoPDF row must
// carry that row's verdict -- TestAcrobatRowsAgreeWithBentoPDF -- so the two
// tables cannot drift apart. A row whose verdict differs from the nearest
// BentoPDF row (Acrobat's wider Remove Hidden Information against Sanitize PDF,
// say) carries NO link, and says why in its witness.
type acrobatTool struct {
	tool
	// bg names BentoPDF rows of tools.go this row overlaps; empty when none does.
	bg []string
}

func a(section, name string, v verdict, witness string, bg ...string) acrobatTool {
	return acrobatTool{tool: tool{section: section, name: name, v: v, ours: witness}, bg: bg}
}

// acrobat is the Acrobat Pro parity table, censused 2026-12-23 from the heads of
// ops, playground and bentogap (54c0785, 8ae2136, 6b184ca) and shallow clones of
// the PDF stack. Verdicts use bentogap's vocabulary; `declined` is a cloud
// service. Paths are in ops unless a row names another repository; `ribbon:N` is
// go-pdfkit/playground ribbon.go:N.
//
// ⛔ BIBLIOGRAPHY LIMIT. helpx.adobe.com answered HTTP 403, so Adobe's tool-centre
// grouping was NOT opened. Opened: adobe.com/acrobat/acrobat-pro.html,
// /acrobat/features.html, /acrobat/online.html and
// /acrobat/pricing/compare-versions.html. A row NAME starting with "†" takes its
// name from the brief's list only, not from an opened Adobe page.
//
// ⛔ OCR carries NO BentoPDF link on purpose. The BentoPDF "OCR PDF" row still
// says `missing`; the fleet has an engine (ops ocr.go, go-images/ocr) and that
// row flips when playground v0.62.0 lands. Linking now would make the agreement
// test fail, and unlinking the row silently would hide the disagreement -- so the
// disagreement is written here.
var acrobat = []acrobatTool{
	// Edit PDF
	a("edit pdf", "Edit text in place", have, `playground ribbon:686 "Replace the words"`, "Edit PDF Text"),
	a("edit pdf", "Edit images in place (move, resize, replace an existing image)", missing,
		"a grep of ops, reader and pdfkit for `ReplaceImage|MoveImage|SwapImage` found 0 hits; `Place` (place.go:80) and `Picture` (picture.go:51) only add"),
	a("edit pdf", "Add text", have, `ribbon "Write in the margin" :754, `+"`pdfops stamp`", "Add Stamps", "Header & Footer"),
	a("edit pdf", "Add image", have, `ribbon:500 "Draw a picture on them", place.go:80`, "Add Watermark"),
	a("edit pdf", "Links: add or edit on an existing PDF", partly,
		"`Doc.Links()` links.go:56 reads only; pdfkit/page.go:113 `AddLink` works for new documents only"),

	// Comment
	a("comment", "Text markup (highlight, underline, strike, squiggly)", have, "ribbon:703,709,715,760; markup.go"),
	a("comment", "Sticky note, FreeText", have, "ribbon:748,754; notes.go:149,304"),
	a("comment", "Shapes (rectangle, oval, arrow)", have, "ribbon:726,732,738; shapes.go:42-46"),
	a("comment", "Pencil/Ink, Polygon, Caret, stamp annotation, attach-file annotation", missing,
		"a grep of ops, reader, pdfkit and forms for `\"Ink\"|\"Polygon\"|\"Caret\"` found 0 hits; annots.go:36 names FileAttachment only to drop it"),

	// Fill & Sign / Certificates
	a("fill & sign", "Fill in forms", have, "ribbon:267, `pdfops fill`"),
	a("fill & sign", "Place a signature", have, "ribbon:507,531", "Sign PDF"),
	a("fill & sign", "Certificate (digital) signature", have, `ribbon:525 "Choose a certificate"`, "Digital Signature"),
	a("fill & sign", "Validate signatures", elsewhere,
		"reader signature validation, no ribbon verb (grep of ribbon for `Validate|Verify` = 0)", "Validate Signature"),

	// Prepare Form
	a("prepare form", "Add fields by hand", have, "ribbon:681, `pdfops addfields` (addfields.go:20)", "Create Fillable Forms"),
	a("prepare form", `Automatic field detection ("Smart form field detection", acrobat-pro.html)`, missing,
		"ribbon:681 needs a selection; no detector in forms or ops"),
	a("prepare form", "JavaScript calculations, validation, formatting (AF* functions)", missing,
		"a grep of forms and ops for `JavaScript|AFSimple|Calculat|/AA` hit only the comment at forms/doc.go:34"),

	// Protect
	a("protect", "Password encryption", have, "ribbon:783; `pdfops encrypt` run.go:83; AES-256 reader/encrypt.go:85,159", "Encrypt PDF"),
	a("protect", "Permissions inspection", have, "ribbon:793, `pdfops permissions`"),
	a("protect", "Certificate security (PubSec, recipients)", missing, "a grep for `PubSec|Recipients` found 0 hits"),

	// Redact
	a("redact", "Mark and apply redactions", partly, "ribbon:770; same gap as BentoPDF's row", "Redact Content"),
	a("redact", `Redact by search or pattern (phone, e-mail, SSN, "Redact sensitive information with AI")`, missing,
		"Find (ribbon:662) and Redact are separate and work one match at a time; no pattern list. Sub-row of Redact Content, which has no BentoPDF counterpart of its own"),
	a("redact", "Remove Hidden Information", partly,
		"`Sanitize` ribbon:585, \"Drop what it says about itself\" :776, \"Drop every annotation\" :595, `pdfops strip`; no sweep for hidden text, overlapping objects or form data. BentoPDF's Sanitize PDF is `have`: the gap is Acrobat's wider sweep, so no link"),

	// Scan & OCR
	a("scan & ocr", "Recognise text (searchable)", have,
		"`pdfops ocr` run.go:76, `ocrtext` :75; ocr.go:156; workflow/nodes.go:104 OCRNode (go-images/ocr/lstm); ribbon:402,407 \"Make it searchable\". Limit: `eng` only, model supplied by the user. ⛔ BentoPDF's OCR PDF row still says `missing` (tools.go) and is not linked: it flips with playground v0.62.0"),
	a("scan & ocr", "Scan clean-up (deskew, blank removal)", have, `ribbon:391 "Straighten the scan", :331; deskew.go:211`, "Deskew PDF", "Remove Blank Pages"),

	// Export PDF
	a("export pdf", "To Word", elsewhere,
		"`pdfops word` run.go:89, office.go:21 `ooxml.WriteWord`; no ribbon verb. BentoPDF's tables hold no PDF to Word row, so no link"),
	a("export pdf", "To Excel", elsewhere, "`pdfops excel` run.go:90, office.go:29", "PDF to Excel"),
	a("export pdf", "To PowerPoint", missing,
		"no verb in run.go:36-102; the halves exist: go-ooxml writepresentation.go, PDF to richdoc in `pdfops markdown`. BentoPDF's tables hold no PDF to PowerPoint row, so no link"),
	a("export pdf", "To image", have, "PDF to JPG, PNG, WebP, BMP and TIFF on the ribbon", "PDF to JPG", "PDF to PNG", "PDF to TIFF"),
	a("export pdf", `To HTML ("Convert to HTML", features.html)`, missing,
		"no verb; the halves exist: go-richdoc `html.Write` (document/write.go:10,99) and the PDF to richdoc reader"),
	a("export pdf", "To RTF", missing, "go-richdoc/rtf is parse-only (no writer file)"),
	a("export pdf", "To text / markdown / data", have, "ribbon:820,865,870; `pdfops text|markdown|tables`", "PDF to Text"),

	// Combine / Organize / Compare
	a("organize", "Combine files", have, "Merge on the Sheet tab (playground ribbon.go:87,457; panel.go:47)", "Merge PDFs"),
	a("organize", "Organize pages (insert, delete, rotate, split, extract, reorder)", have, "ribbon:326 and others",
		"Organize Pages", "Split PDFs", "Delete Pages", "Rotate PDF", "Extract Pages"),
	a("organize", "Compare files", partly, "ribbon:810; compare.go:131; no side-by-side or overlay view", "Compare PDFs"),
	a("organize", "Attachments", have, "ribbon:361; attach.go:54,68", "Add Attachments"),

	// Measure †
	a("measure", "† Distance, perimeter and area; geospatial", missing, "a grep for `/Measure` and `func .*Measure` found 0 hits"),

	// Accessibility † (auto-tagging is named on acrobat-pro.html)
	a("accessibility", "† Accessibility checker (PDF/UA, WCAG)", missing, "no checker found in conformance, ops or reader"),
	a("accessibility", "† Autotag an existing PDF", missing, "no tagger; structtree.go:116,151 only carries an existing tree through"),
	a("accessibility", "† Tagged output from conversions", partly,
		"pdfkit/structure.go:14-29 and document.go:414-417 write StructElem, MCID and MarkInfo; a grep of html2pdf, document, doc2pdf, latex and convert for `Tagged|StructElem|BeginTag` found 0 hits"),

	// Print production / standards †
	a("print production", "† Preflight", missing, "a grep across the sweep for `Preflight|veraPDF` found 0 hits"),
	a("print production", "† Output preview, separations, overprint", missing,
		"render/space.go:152-244 renders Separation/DeviceN; a grep of render for `overprint|OPM` found 0 hits"),
	a("print production", "† PDF/A validate and convert", missing,
		"a grep for `PDF/A|pdfaid` found 0 hits; catalogue.go only preserves OutputIntents"),
	a("print production", "† PDF/X validate and convert", missing, "a grep for `PDF/X|GTS_PDFX` found 0 hits"),

	// Page tools † (Bates)
	a("page tools", "† Bates numbering", have, "ribbon:480", "Bates Numbering"),
	a("page tools", "Header & footer", have, "ribbon:495", "Header & Footer"),
	a("page tools", "Watermark", have, "ribbon:470", "Add Watermark"),
	a("page tools", "Background", elsewhere, "`pdfops underlay`; no ribbon verb"),
	a("page tools", "Stamps", have, "`pdfops stamp`, ribbon", "Add Stamps"),
	a("page tools", "Bookmarks", have, "ribbon:605,614,619", "Edit Bookmarks"),
	a("page tools", "Page labels", elsewhere, "pagelabels.go:72, `pdfops labels`"),
	a("page tools", "† Layers (OCG)", elsewhere, "layers.go:45-114, `pdfops layers`"),

	// Automate / Optimize / Other
	a("other", "Action Wizard, batch processing", have, "Workflow tab ribbon:538,563,568; `pdfops workflow`", "PDF Workflow Builder"),
	a("other", "Optimize PDF (downsample, unembed, audit space)", partly,
		"ribbon:630 and protect.go:10 pack object streams only; a grep for `Downsample|Optimize` found 0 hits. BentoPDF's Compress PDF is `have`, so no link"),
	a("other", "† Rich media, 3D", missing, "a grep for `RichMedia|3D` found 0 hits"),
	a("other", "† Index, advanced search across files", missing,
		"the only `\"Index\"` hits are xref and fill (fill.go:470, reader/xref.go:282); Find works on one document"),
	a("other", "† Portfolios", missing, "catalogue.go:58 only preserves `/Collection`"),
	a("other", "Request e-signatures, bulk send (Pro only, compare-versions.html)", declined,
		"needs Adobe Sign servers, accounts and tracking: a cloud service. BentoPDF's tables hold no such row"),
	a("other", "Share for review, PDF Spaces", declined, "cloud service; coedit CRDT is our own peer, not Adobe's review service"),
	a("other", `AI Assistant (features.html "AI productivity")`, declined, "cloud LLM; local-LLM policy"),
}

// acrobatTools is the table as plain rows, which is what report takes.
func acrobatTools() []tool {
	rows := make([]tool, len(acrobat))
	for i, r := range acrobat {
		rows[i] = r.tool
	}
	return rows
}
