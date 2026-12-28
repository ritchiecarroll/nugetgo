package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"html/template"
	"io"
	"strings"
)

// breaks escapes text and lets a line break after each '/' and before each '.', so that a long module path or package ID
// does not break inside a word. The breaks are markup, so copied text and the filter see none of them.
func breaks(text string) template.HTML {
	return template.HTML(strings.NewReplacer("/", "/<wbr>", ".", "<wbr>.").Replace(template.HTMLEscapeString(text)))
}

// repoName is owner/name of a repository on GitHub, and the whole URL of any other.
func repoName(url string) string {
	return strings.TrimPrefix(url, "https://github.com/")
}

// page is the site's only template. html/template escapes every value by context, so text taken
// from mappings.txt cannot inject markup, script or unsafe URLs into the page.
var page = template.Must(template.New("index").Funcs(template.FuncMap{"breaks": breaks, "repoName": repoName}).Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src '{{.ScriptHash}}'; style-src '{{.StyleHash}}'; img-src https://go2cs.net; base-uri 'none'; form-action 'none'">
<title>nugetgo: Go module to NuGet package registry</title>
<link rel="icon" href="https://go2cs.net/images/go2cs.ico" type="image/x-icon">
<style>{{.Style}}</style>
</head>
<body>
<main>
<h1><a href="https://go2cs.net"><img src="https://go2cs.net/images/go2cs-small.png" height="35" align="absmiddle" alt="go2cs logo"></a> nugetgo</h1>
<p class="lead">Go modules as NuGet packages, converted to C# by <a href="https://go2cs.net">go2cs</a>.</p>
<p>Add one to a .NET project with its package name from the table:</p>
<pre><code>dotnet add package nugetgo.github.com.google.uuid</code></pre>
<p>The source repository of each package has an example, and the results of the module's own Go tests. When you convert a Go program of your own with <code>go2cs -recurse=nuget</code>, it uses these packages by itself.</p>
{{if .Rows}}
<div class="controls" id="controls" hidden>
<input id="filter" type="search" placeholder="Filter packages" aria-label="Filter packages" autocomplete="off" spellcheck="false">
</div>
<p class="count">{{if eq (len .Rows) 1}}1 package{{else}}{{len .Rows}} packages{{end}}</p>
<p class="legend"><b class="status-community">community</b>: converted by the go2cs project or another third party, not by the module's authors. <b class="status-canonical">canonical</b>: published by the module's own organization.</p>
<div class="scroll">
<table id="mappings">
<thead>
<tr>
<th scope="col"><button type="button" data-col="0">Go module</button></th>
<th scope="col"><button type="button" data-col="1">NuGet package</button></th>
<th scope="col"><button type="button" data-col="2">Status</button></th>
<th scope="col"><button type="button" data-col="3">Source repository</button></th>
</tr>
</thead>
<tbody>
{{range .Rows}}<tr class="row-{{.Status}}">
<td class="mono">{{breaks .ModulePath}}</td>
<td class="mono"><a href="https://www.nuget.org/packages/{{.NuGetID}}">{{breaks .NuGetID}}</a></td>
<td><span class="status">{{.Status}}</span></td>
<td class="mono"><a href="{{.SourceRepo}}">{{breaks (repoName .SourceRepo)}}</a></td>
</tr>
{{end}}</tbody>
</table>
</div>
<p class="empty" id="nomatch" hidden>No packages match the filter.</p>
{{else}}
<p class="empty">No mappings are registered yet.</p>
{{end}}
<h2>If something does not work</h2>
<p>Open an issue at <a href="https://github.com/ritchiecarroll/go2cs/issues/new/choose">go2cs</a>, with a small program, what it prints, and what the Go original prints. <a href="https://go2cs.net/KnownIssues.html">Known issues</a> lists what is known, with ways around it.</p>
<h2>About this registry</h2>
<p>nugetgo maps Go module paths to the NuGet packages that hold their C# conversions. go2cs reads it when it converts with <code>-recurse=nuget</code>: a dependency listed here becomes a reference to its package instead of a fresh conversion. This page is generated from <a href="v1/mappings.txt">v1/mappings.txt</a>, which is the single source of truth and also names the date and the contact of each row.</p>
<p>A package ID is <code>nugetgo.</code> followed by the dotted module path, whoever publishes it: <code>github.com/example/widget/v2</code> becomes <code>nugetgo.github.com.example.widget.v2</code>, or a hash-shortened form where that ID cannot be used. The <code>go.</code> prefix is the converted Go standard library's.</p>
<p>To add or change a mapping, open a pull request at <a href="https://github.com/ritchiecarroll/nugetgo">ritchiecarroll/nugetgo</a>; <a href="https://github.com/ritchiecarroll/nugetgo/blob/main/CONTRIBUTING.md">CONTRIBUTING.md</a> says how. Data: CC0-1.0.</p>
</main>
{{if .Rows}}<script>{{.Script}}</script>{{end}}
</body>
</html>
`))

const style = `
:root {
  color-scheme: light dark;
  --bg: #ffffff;
  --fg: #1f2328;
  --muted: #59636e;
  --border: #d1d9e0;
  --head: #f6f8fa;
  --link: #0969da;
  --canonical: #1a7f37;
  --community: #9a6700;
  --withdrawn: #82071e;
}
@media (prefers-color-scheme: dark) {
  :root {
    --bg: #0d1117;
    --fg: #e6edf3;
    --muted: #9198a1;
    --border: #3d444d;
    --head: #151b23;
    --link: #4493f8;
    --canonical: #3fb950;
    --community: #d29922;
    --withdrawn: #f85149;
  }
}
* { box-sizing: border-box; }
body {
  margin: 0;
  background: var(--bg);
  color: var(--fg);
  font: 16px/1.5 system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
}
main { max-width: 72rem; margin: 0 auto; padding: 2rem 1rem; }
h1 { margin: 0 0 1rem; font-size: 2rem; }
h1 img { vertical-align: middle; }
a { color: var(--link); }
.controls { margin: 1.5rem 0 0.5rem; }
#filter {
  width: 100%;
  max-width: 28rem;
  padding: 0.5rem 0.75rem;
  font: inherit;
  color: inherit;
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: 6px;
}
.count { color: var(--muted); font-size: 0.875rem; }
.scroll { overflow-x: auto; border: 1px solid var(--border); border-radius: 6px; }
table { width: 100%; border-collapse: collapse; font-size: 0.875rem; }
th, td { padding: 0.5rem 0.75rem; text-align: left; vertical-align: top; border-bottom: 1px solid var(--border); }
tbody tr:last-child td { border-bottom: 0; }
th { background: var(--head); white-space: nowrap; }
th button {
  font: inherit;
  font-weight: 600;
  color: inherit;
  background: none;
  border: 0;
  padding: 0;
  cursor: pointer;
}
th[aria-sort="ascending"] button::after { content: " \25B2"; }
th[aria-sort="descending"] button::after { content: " \25BC"; }
.mono { font-family: ui-monospace, SFMono-Regular, Consolas, monospace; overflow-wrap: break-word; }
.status { font-weight: 600; }
.row-canonical .status { color: var(--canonical); }
.row-community .status { color: var(--community); }
.row-withdrawn .status { color: var(--withdrawn); }
.row-withdrawn td { color: var(--muted); }
.lead { font-size: 1.125rem; }
.legend { font-size: 0.875rem; }
.status-canonical { color: var(--canonical); }
.status-community { color: var(--community); }
pre {
  margin: 0 0 1rem;
  padding: 0.75rem 1rem;
  overflow-x: auto;
  background: var(--head);
  border: 1px solid var(--border);
  border-radius: 6px;
}
code { font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 0.9em; }
h2 { margin: 2rem 0 0.5rem; font-size: 1.25rem; }
.empty { padding: 1rem; border: 1px dashed var(--border); border-radius: 6px; color: var(--muted); }
`

const script = `
(function () {
  "use strict";
  var table = document.getElementById("mappings");
  if (!table) { return; }
  var tbody = table.tBodies[0];
  var rows = Array.prototype.slice.call(tbody.rows);
  var filter = document.getElementById("filter");
  var nomatch = document.getElementById("nomatch");
  document.getElementById("controls").hidden = false;

  filter.addEventListener("input", function () {
    var q = filter.value.trim().toLowerCase();
    var shown = 0;
    rows.forEach(function (r) {
      var match = q === "" || r.textContent.toLowerCase().indexOf(q) !== -1;
      r.hidden = !match;
      if (match) { shown++; }
    });
    nomatch.hidden = shown !== 0;
  });

  var headers = table.tHead.rows[0].cells;
  Array.prototype.forEach.call(table.tHead.querySelectorAll("button[data-col]"), function (button) {
    button.addEventListener("click", function () {
      var col = Number(button.getAttribute("data-col"));
      var th = button.parentNode;
      var ascending = th.getAttribute("aria-sort") !== "ascending";
      Array.prototype.forEach.call(headers, function (h) { h.removeAttribute("aria-sort"); });
      th.setAttribute("aria-sort", ascending ? "ascending" : "descending");
      rows.sort(function (x, y) {
        var c = x.cells[col].textContent.localeCompare(y.cells[col].textContent, undefined, { numeric: true, sensitivity: "base" });
        return ascending ? c : -c;
      });
      rows.forEach(function (r) { tbody.appendChild(r); });
    });
  });
})();
`

func cspHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
}

// Render writes the site's index page for rows. An empty rows slice renders the empty state.
func Render(w io.Writer, rows []Row) error {
	var buf bytes.Buffer
	err := page.Execute(&buf, struct {
		Rows       []Row
		Style      template.CSS
		Script     template.JS
		StyleHash  string
		ScriptHash string
	}{
		Rows:       rows,
		Style:      template.CSS(style),
		Script:     template.JS(script),
		StyleHash:  cspHash(style),
		ScriptHash: cspHash(script),
	})
	if err != nil {
		return err
	}
	_, err = w.Write(buf.Bytes())
	return err
}
