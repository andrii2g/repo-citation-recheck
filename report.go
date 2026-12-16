package main

import (
	"fmt"
	"html/template"
	"io"
)

func renderReport(w io.Writer, report Report) error {
	return reportTemplate.Execute(w, report)
}

func formatRange(start, end int) string {
	if start == end {
		return fmt.Sprintf("Line %d", start)
	}
	return fmt.Sprintf("Lines %d–%d", start, end)
}

func statusLabel(status Status) string {
	switch status {
	case statusMatches:
		return "Still matches"
	case statusMoved:
		return "Moved"
	case statusChanged:
		return "Changed"
	case statusInvalidOriginal:
		return "Invalid original"
	default:
		return string(status)
	}
}

var reportTemplate = template.Must(template.New("proof").Funcs(template.FuncMap{
	"lineRange":   formatRange,
	"statusLabel": statusLabel,
}).Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Citation recheck</title>
  <style>
    :root { color-scheme: light; background: #f4f6f7; color: #1a2630; }
    * { box-sizing: border-box; }
    body { margin: 0; font: 1rem/1.5 system-ui, sans-serif; }
    main { margin: auto; max-width: 65rem; padding: 2.5rem 1.25rem 4rem; }
    header { border-bottom: 2px solid #293e52; margin-bottom: 1.75rem; padding-bottom: 1.25rem; }
    h1, h2, h3, p { margin: 0; }
    h1 { font-size: clamp(1.8rem, 4vw, 2.5rem); line-height: 1.15; margin-bottom: .65rem; }
    h2 { font-size: 1.2rem; line-height: 1.3; overflow-wrap: anywhere; }
    h3, dt { color: #42586a; font-size: .85rem; font-weight: 650; }
    code { font: .9em ui-monospace, SFMono-Regular, Consolas, monospace; }
    .citation { background: #fff; border: 1px solid #cdd7dd; border-radius: .55rem; margin-bottom: 1rem; padding: 1.25rem; }
    .citation-heading { align-items: baseline; display: flex; flex-wrap: wrap; gap: .45rem 1rem; justify-content: space-between; }
    .status { border: 1px solid; border-radius: .3rem; font-size: .85rem; font-weight: 650; padding: .15rem .5rem; }
    [data-status="matches"] .status { background: #e4f2eb; border-color: #9bc5ae; color: #1e553a; }
    [data-status="moved"] .status { background: #e7f1fb; border-color: #9fbee2; color: #214f7d; }
    [data-status="changed"] .status { background: #fbefd8; border-color: #ddbc78; color: #6a450e; }
    [data-status="invalid_original"] .status { background: #fbe9ec; border-color: #deafb9; color: #862b3d; }
    .path { color: #42586a; margin-top: .25rem; overflow-wrap: anywhere; white-space: pre-wrap; }
    .location-grid { display: grid; gap: .7rem 1.25rem; grid-template-columns: repeat(2, minmax(0, 1fr)); margin: 1rem 0; }
    .commit { font-variant-ligatures: none; overflow-wrap: anywhere; }
    dd { margin: .2rem 0 0; }
    ul { list-style: none; margin: 0; padding: 0; }
    .evidence { margin-top: 1rem; }
    pre { background: #f3f6f8; border: 1px solid #dae2e8; border-radius: .3rem; margin: .3rem 0 0; overflow-x: auto; padding: .6rem .75rem; tab-size: 4; }
    @media (max-width: 34rem) {
      main { padding: 1.5rem .75rem 2.5rem; }
      .citation { padding: 1rem; }
      .location-grid { grid-template-columns: minmax(0, 1fr); }
    }
  </style>
</head>
<body>
<main>
  <header>
    <h1>Citation recheck</h1>
    <p>Target commit <code class="commit">{{.TargetCommit}}</code></p>
  </header>
  {{- range .Results}}
  <article class="citation" data-status="{{.Status}}">
    <div class="citation-heading">
      <h2>{{.Citation.ID}}</h2>
      <span class="status">{{statusLabel .Status}}</span>
    </div>
    <p class="path"><code>{{.Citation.Path}}</code></p>
    <dl class="location-grid">
      <div>
        <dt>Cited location</dt>
        <dd>{{lineRange .Citation.StartLine .Citation.EndLine}}</dd>
        <dd><code class="commit">{{if .OriginalCommit}}{{.OriginalCommit}}{{else}}{{.Citation.Commit}}{{end}}</code></dd>
      </div>
      <div>
        <dt>Target location</dt>
        <dd>{{if .TargetRanges}}<ul aria-label="Matching line ranges">
          {{range .TargetRanges}}<li>{{lineRange .StartLine .EndLine}}</li>{{end}}
        </ul>{{else if eq .Status "invalid_original"}}Search skipped{{else}}No exact match{{end}}</dd>
      </div>
    </dl>
    <p>{{.Reason}}</p>
    <div class="evidence">
      <h3>Quoted text</h3>
      <pre><code>{{.Citation.Quote}}</code></pre>
    </div>
    {{- if and (eq .Status "invalid_original") .OriginalText}}
    <div class="evidence">
      <h3>Text at the cited lines</h3>
      <pre><code>{{.OriginalText}}</code></pre>
    </div>
    {{- end}}
  </article>
  {{- else}}
  <p>No citations supplied.</p>
  {{- end}}
</main>
</body>
</html>
`))
