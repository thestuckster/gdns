package internal

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

var tmpl = template.Must(template.New("").Parse(`
{{define "layout"}}
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>GDNS</title>
    <script src="https://unpkg.com/htmx.org@2.0.4/dist/htmx.min.js"></script>
    <style>
        *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
        body {
            font-family: system-ui, -apple-system, sans-serif;
            background: #f0f2f5;
            color: #1a1a2e;
            padding: 2rem;
            min-height: 100vh;
        }
        header {
            margin-bottom: 2rem;
        }
        header h1 {
            font-size: 1.6rem;
            font-weight: 700;
            letter-spacing: -0.5px;
        }
        header p {
            color: #6b7280;
            font-size: 0.875rem;
            margin-top: 0.25rem;
        }
        .card {
            background: white;
            border-radius: 10px;
            box-shadow: 0 1px 4px rgba(0,0,0,0.08);
            overflow: hidden;
            margin-bottom: 1.5rem;
        }
        table {
            width: 100%;
            border-collapse: collapse;
        }
        thead th {
            background: #1e293b;
            color: #e2e8f0;
            text-align: left;
            padding: 0.75rem 1.1rem;
            font-size: 0.8rem;
            font-weight: 600;
            text-transform: uppercase;
            letter-spacing: 0.06em;
        }
        tbody tr { transition: background 0.1s; }
        tbody tr:hover td { background: #f8fafc; }
        td {
            padding: 0.75rem 1.1rem;
            border-bottom: 1px solid #f1f5f9;
            font-size: 0.9rem;
            vertical-align: middle;
        }
        tbody tr:last-child td { border-bottom: none; }
        .mono { font-family: ui-monospace, monospace; font-size: 0.85rem; }
        td input[type=text] {
            font-family: ui-monospace, monospace;
            font-size: 0.85rem;
            border: 1px solid #cbd5e1;
            border-radius: 5px;
            padding: 0.35rem 0.6rem;
            width: 100%;
            outline: none;
            transition: border-color 0.15s, box-shadow 0.15s;
        }
        td input[type=text]:focus {
            border-color: #6366f1;
            box-shadow: 0 0 0 3px rgba(99,102,241,0.15);
        }
        .actions { display: flex; gap: 0.4rem; }
        button {
            cursor: pointer;
            border: none;
            border-radius: 5px;
            padding: 0.35rem 0.75rem;
            font-size: 0.8rem;
            font-weight: 500;
            transition: opacity 0.15s, transform 0.1s;
            white-space: nowrap;
        }
        button:active { transform: scale(0.97); }
        button:hover { opacity: 0.88; }
        .btn-edit   { background: #e0e7ff; color: #4338ca; }
        .btn-delete { background: #fee2e2; color: #dc2626; }
        .btn-save   { background: #dcfce7; color: #16a34a; }
        .btn-cancel { background: #f1f5f9; color: #64748b; }
        .add-form {
            padding: 1.25rem 1.5rem;
            display: flex;
            gap: 1rem;
            align-items: flex-end;
            flex-wrap: wrap;
        }
        .add-form .field {
            display: flex;
            flex-direction: column;
            gap: 0.3rem;
            flex: 1;
            min-width: 180px;
        }
        .add-form label {
            font-size: 0.78rem;
            font-weight: 600;
            color: #475569;
            text-transform: uppercase;
            letter-spacing: 0.05em;
        }
        .add-form input[type=text] {
            font-family: ui-monospace, monospace;
            font-size: 0.875rem;
            border: 1px solid #cbd5e1;
            border-radius: 5px;
            padding: 0.5rem 0.75rem;
            outline: none;
            transition: border-color 0.15s, box-shadow 0.15s;
        }
        .add-form input[type=text]:focus {
            border-color: #6366f1;
            box-shadow: 0 0 0 3px rgba(99,102,241,0.15);
        }
        .btn-add {
            background: #6366f1;
            color: white;
            padding: 0.5rem 1.25rem;
            font-size: 0.875rem;
            border-radius: 6px;
            align-self: flex-end;
        }
        .empty-row td {
            text-align: center;
            color: #94a3b8;
            padding: 2rem;
            font-size: 0.875rem;
        }
    </style>
</head>
<body>
    <header>
        <h1>GDNS</h1>
        <p>Local DNS record management</p>
    </header>

    <div class="card">
        <table>
            <thead>
                <tr>
                    <th>Hostname</th>
                    <th>IP Address</th>
                    <th style="width:150px">Actions</th>
                </tr>
            </thead>
            <tbody id="entries-body">
                {{if .Entries}}
                    {{range .Entries}}{{template "row" .}}{{end}}
                {{else}}
                    <tr class="empty-row"><td colspan="3">No DNS entries yet — add one below.</td></tr>
                {{end}}
            </tbody>
        </table>
    </div>

    <div class="card">
        <form class="add-form"
              hx-post="/entries"
              hx-target="#entries-body"
              hx-swap="beforeend"
              hx-on::after-request="if(event.detail.successful) this.reset()">
            <div class="field">
                <label for="add-name">Hostname</label>
                <input id="add-name" type="text" name="name" placeholder="host.domain." required>
            </div>
            <div class="field">
                <label for="add-ip">IP Address</label>
                <input id="add-ip" type="text" name="ip" placeholder="192.168.1.1" required>
            </div>
            <button type="submit" class="btn-add">Add Entry</button>
        </form>
    </div>
</body>
</html>
{{end}}

{{define "row"}}
<tr id="entry-{{.ID}}">
    <td class="mono">{{.Name}}</td>
    <td class="mono">{{.IP}}</td>
    <td>
        <div class="actions">
            <button class="btn-edit"
                    hx-get="/entries/{{.ID}}/edit"
                    hx-target="#entry-{{.ID}}"
                    hx-swap="outerHTML">Edit</button>
            <button class="btn-delete"
                    hx-delete="/entries/{{.ID}}"
                    hx-target="#entry-{{.ID}}"
                    hx-swap="outerHTML"
                    hx-confirm="Delete {{.Name}}?">Delete</button>
        </div>
    </td>
</tr>
{{end}}

{{define "editRow"}}
<tr id="entry-{{.ID}}">
    <td><input type="text" name="name" value="{{.Name}}"></td>
    <td><input type="text" name="ip" value="{{.IP}}"></td>
    <td>
        <div class="actions">
            <button class="btn-save"
                    hx-put="/entries/{{.ID}}"
                    hx-include="closest tr"
                    hx-target="closest tr"
                    hx-swap="outerHTML">Save</button>
            <button class="btn-cancel"
                    hx-get="/entries/{{.ID}}/cancel"
                    hx-target="closest tr"
                    hx-swap="outerHTML">Cancel</button>
        </div>
    </td>
</tr>
{{end}}
`))

// WebServer serves the HTMX management UI.
type WebServer struct {
	db   *DB
	addr string
}

func NewWebServer(db *DB, port int) *WebServer {
	return &WebServer{
		db:   db,
		addr: fmt.Sprintf(":%d", port),
	}
}

// Start registers routes and blocks serving HTTP.
func (ws *WebServer) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", ws.handleIndex)
	mux.HandleFunc("GET /entries/{id}/edit", ws.handleEditForm)
	mux.HandleFunc("GET /entries/{id}/cancel", ws.handleCancelEdit)
	mux.HandleFunc("POST /entries", ws.handleAddEntry)
	mux.HandleFunc("PUT /entries/{id}", ws.handleUpdateEntry)
	mux.HandleFunc("DELETE /entries/{id}", ws.handleDeleteEntry)
	log.Printf("Web UI listening on http://localhost%s\n", ws.addr)
	return http.ListenAndServe(ws.addr, mux)
}

func (ws *WebServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	entries, err := ws.db.ListAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "layout", map[string]any{"Entries": entries}); err != nil {
		log.Printf("template error: %v", err)
	}
}

func (ws *WebServer) handleEditForm(w http.ResponseWriter, r *http.Request) {
	entry, ok := ws.entryByID(w, r)
	if !ok {
		return
	}
	if err := tmpl.ExecuteTemplate(w, "editRow", entry); err != nil {
		log.Printf("template error: %v", err)
	}
}

func (ws *WebServer) handleCancelEdit(w http.ResponseWriter, r *http.Request) {
	entry, ok := ws.entryByID(w, r)
	if !ok {
		return
	}
	if err := tmpl.ExecuteTemplate(w, "row", entry); err != nil {
		log.Printf("template error: %v", err)
	}
}

func (ws *WebServer) handleAddEntry(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form data", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	ip := strings.TrimSpace(r.FormValue("ip"))
	if name == "" || ip == "" {
		http.Error(w, "name and ip are required", http.StatusBadRequest)
		return
	}
	if err := ws.db.Add(DNSEntry{Name: name, IP: ip}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	entry, err := ws.db.GetByName(name)
	if err != nil || entry == nil {
		http.Error(w, "failed to retrieve new entry", http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "row", entry); err != nil {
		log.Printf("template error: %v", err)
	}
}

func (ws *WebServer) handleUpdateEntry(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form data", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	ip := strings.TrimSpace(r.FormValue("ip"))
	if name == "" || ip == "" {
		http.Error(w, "name and ip are required", http.StatusBadRequest)
		return
	}
	entry := DNSEntry{ID: id, Name: name, IP: ip}
	if err := ws.db.UpdateByID(entry); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "row", entry); err != nil {
		log.Printf("template error: %v", err)
	}
}

func (ws *WebServer) handleDeleteEntry(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := ws.db.RemoveByID(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// empty response removes the row via outerHTML swap
	w.WriteHeader(http.StatusOK)
}

// entryByID is a helper that parses the {id} path value and fetches the entry.
func (ws *WebServer) entryByID(w http.ResponseWriter, r *http.Request) (*DNSEntry, bool) {
	id, err := parseID(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return nil, false
	}
	entry, err := ws.db.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return nil, false
	}
	if entry == nil {
		http.Error(w, "entry not found", http.StatusNotFound)
		return nil, false
	}
	return entry, true
}

func parseID(r *http.Request) (int, error) {
	return strconv.Atoi(r.PathValue("id"))
}
