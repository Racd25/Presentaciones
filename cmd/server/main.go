package main

import (
	"context"
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Racd25/Presentaciones/internal/audit"
	"github.com/Racd25/Presentaciones/internal/auth"
	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
)

type ctxKey struct{}

type Server struct {
	db     *sql.DB
	tmpl   map[string]*template.Template
	secret string
	audit  *audit.Logger
}

// withTenant: toda consulta de negocio vive dentro de una transacción con tenant seteado
func (s *Server) withTenant(ctx context.Context, cid string, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.circuit_id', $1, true)`, cid); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("sid")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, err := auth.Verify(s.secret, c.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	})
}

func (s *Server) viewLogin(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT codigo, nombre FROM circuitos ORDER BY nombre`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	type circ struct{ Codigo, Nombre string }
	var cs []circ
	for rows.Next() {
		var c circ
		rows.Scan(&c.Codigo, &c.Nombre)
		cs = append(cs, c)
	}
	s.tmpl["login"].ExecuteTemplate(w, "layout", map[string]any{"Circuitos": cs, "Error": r.URL.Query().Get("error") != ""})
}

func (s *Server) doLogin(w http.ResponseWriter, r *http.Request) {
	codigo := r.PostFormValue("circuito")
	username := r.PostFormValue("username")
	password := r.PostFormValue("password")
	fail := func() { http.Redirect(w, r, "/login?error=1", http.StatusSeeOther) }

	var cid string
	if err := s.db.QueryRowContext(r.Context(),
		`SELECT id FROM circuitos WHERE codigo=$1`, codigo).Scan(&cid); err != nil {
		fail() // mismo mensaje genérico: no revelamos qué falló
		return
	}
	var uid, hash string
	err := s.withTenant(r.Context(), cid, func(tx *sql.Tx) error {
		return tx.QueryRowContext(r.Context(),
			`SELECT id, password_hash FROM usuarios WHERE username=$1 AND activo`,
			username).Scan(&uid, &hash)
	})
	if err != nil {
		fail()
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		fail()
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: "sid", Value: auth.Sign(s.secret, uid, cid, 8*time.Hour),
		Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 8 * 3600,
	})
	http.Redirect(w, r, "/menu", http.StatusSeeOther)
}

func (s *Server) doLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: "sid", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) viewMenu(w http.ResponseWriter, r *http.Request) {
	id := r.Context().Value(ctxKey{}).(auth.Identity)
	var count int
	err := s.withTenant(r.Context(), id.CircuitID, func(tx *sql.Tx) error {
		return tx.QueryRowContext(r.Context(), `SELECT count(*) FROM imputados`).Scan(&count)
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.tmpl["menu"].ExecuteTemplate(w, "layout", map[string]any{"Imputados": count})
}

func main() {
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	aud, err := audit.New(context.Background(), os.Getenv("MONGO_URL"))
	if err != nil {
		log.Fatal(err)
	}

	pages := []string{"login", "menu", "registros", "nueva"}
	tmpl := make(map[string]*template.Template, len(pages))
	for _, p := range pages {
		tmpl[p] = template.Must(template.ParseFiles(
			"templates/layout.html",
			"templates/"+p+".html",
		))
	}

	s := &Server{
		db:     db,
		tmpl:   tmpl,
		secret: os.Getenv("SESSION_SECRET"),
		audit:  aud,
	}

	mux := http.NewServeMux()

	// estáticos + service worker en la raíz (scope "/")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /sw.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/sw.js")
	})

	// públicas
	mux.HandleFunc("GET /login", s.viewLogin)
	mux.HandleFunc("POST /login", s.doLogin)
	mux.HandleFunc("POST /logout", s.doLogout)

	// protegidas
	mux.Handle("GET /menu", s.requireAuth(http.HandlerFunc(s.viewMenu)))
	mux.Handle("GET /registros", s.requireAuth(http.HandlerFunc(s.viewRegistros)))
	mux.Handle("GET /registros/nueva", s.requireAuth(http.HandlerFunc(s.viewNueva)))
	mux.Handle("POST /registros", s.requireAuth(http.HandlerFunc(s.doCreate)))
	mux.Handle("POST /registros/{id}/eliminar", s.requireAuth(http.HandlerFunc(s.doDelete)))

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "db down", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/menu", http.StatusSeeOther)
	})

	log.Println("escuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
