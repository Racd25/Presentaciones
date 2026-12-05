package main

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/Racd25/Presentaciones/internal/audit"
	"github.com/Racd25/Presentaciones/internal/auth"
)

var errForbidden = errors.New("forbidden")

type presentacionRow struct {
	ID, Causa, Imputado, Documento, Sala, Estatus string
	Fecha                                         time.Time
}

type opcion struct{ ID, Label string }

func (s *Server) viewRegistros(w http.ResponseWriter, r *http.Request) {
	id := r.Context().Value(ctxKey{}).(auth.Identity)
	var rows []presentacionRow
	err := s.withTenant(r.Context(), id.CircuitID, func(tx *sql.Tx) error {
		q, err := tx.QueryContext(r.Context(), `
			SELECT p.id, e.codigo_causa, i.nombres || ' ' || i.apellidos, i.documento,
			       p.fecha_presentacion, coalesce(p.sala,''), p.estatus
			  FROM presentaciones p
			  JOIN expedientes e ON e.id = p.expediente_id
			  JOIN imputados i  ON i.id = e.imputado_id
			 WHERE p.eliminado = false
			 ORDER BY p.fecha_presentacion DESC`)
		if err != nil {
			return err
		}
		defer q.Close()
		for q.Next() {
			var p presentacionRow
			if err := q.Scan(&p.ID, &p.Causa, &p.Imputado, &p.Documento, &p.Fecha, &p.Sala, &p.Estatus); err != nil {
				return err
			}
			rows = append(rows, p)
		}
		return q.Err()
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.tmpl["registros"].ExecuteTemplate(w, "layout", rows)
}

func (s *Server) viewNueva(w http.ResponseWriter, r *http.Request) {
	id := r.Context().Value(ctxKey{}).(auth.Identity)
	var ops []opcion
	err := s.withTenant(r.Context(), id.CircuitID, func(tx *sql.Tx) error {
		q, err := tx.QueryContext(r.Context(), `
			SELECT e.id, e.codigo_causa || ' — ' || i.nombres || ' ' || i.apellidos
			  FROM expedientes e JOIN imputados i ON i.id = e.imputado_id
			 ORDER BY e.codigo_causa`)
		if err != nil {
			return err
		}
		defer q.Close()
		for q.Next() {
			var o opcion
			if err := q.Scan(&o.ID, &o.Label); err != nil {
				return err
			}
			ops = append(ops, o)
		}
		return q.Err()
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.tmpl["nueva"].ExecuteTemplate(w, "layout", ops)
}

func (s *Server) doCreate(w http.ResponseWriter, r *http.Request) {
	id := r.Context().Value(ctxKey{}).(auth.Identity)
	expID := r.PostFormValue("expediente_id")
	sala := r.PostFormValue("sala")
	obs := r.PostFormValue("observaciones")
	clientID := r.PostFormValue("client_id")
	if clientID != "" && len(clientID) != 36 {
		http.Error(w, "client_id inválido", 400)
		return
	}
	fecha, err := time.ParseInLocation("2006-01-02T15:04", r.PostFormValue("fecha"), time.Local)
	if err != nil || expID == "" {
		http.Error(w, "datos inválidos", 400)
		return
	}
	var newID string
	err = s.withTenant(r.Context(), id.CircuitID, func(tx *sql.Tx) error {
		var rol string
		if err := tx.QueryRowContext(r.Context(), `SELECT rol FROM usuarios WHERE id=$1`, id.UserID).Scan(&rol); err != nil {
			return err
		}
		if rol != "recepcion" && rol != "admin" && rol != "juez" {
			return errForbidden
		}
		if clientID != "" {
			err := tx.QueryRowContext(r.Context(), `
				INSERT INTO presentaciones (circuit_id, expediente_id, fecha_presentacion, sala, observaciones, creado_por, client_id)
				VALUES ($1,$2,$3,$4,$5,$6,$7)
				ON CONFLICT (client_id) DO NOTHING
				RETURNING id`,
				id.CircuitID, expID, fecha, sala, obs, id.UserID, clientID).Scan(&newID)
			if errors.Is(err, sql.ErrNoRows) {
				// Ya existía: es un reintento, no un duplicado
				return tx.QueryRowContext(r.Context(),
					`SELECT id FROM presentaciones WHERE client_id=$1`, clientID).Scan(&newID)
			}
			return err
		}
		return tx.QueryRowContext(r.Context(), `
			INSERT INTO presentaciones (circuit_id, expediente_id, fecha_presentacion, sala, observaciones, creado_por)
			VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
			id.CircuitID, expID, fecha, sala, obs, id.UserID).Scan(&newID)
	})
	if errors.Is(err, errForbidden) {
		http.Error(w, "prohibido", 403)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.audit.Log(r.Context(), audit.Entry{
		UserID: id.UserID, CircuitID: id.CircuitID, Action: "create_presentacion",
		Entity: "presentaciones", EntityID: newID, IP: r.RemoteAddr,
		Detail: map[string]any{"expediente_id": expID, "fecha": fecha, "client_id": clientID},
	})
	http.Redirect(w, r, "/registros", http.StatusSeeOther)
}

func (s *Server) doDelete(w http.ResponseWriter, r *http.Request) {
	id := r.Context().Value(ctxKey{}).(auth.Identity)
	pid := r.PathValue("id")
	var causa string
	var fecha time.Time
	err := s.withTenant(r.Context(), id.CircuitID, func(tx *sql.Tx) error {
		var rol string
		if err := tx.QueryRowContext(r.Context(), `SELECT rol FROM usuarios WHERE id=$1`, id.UserID).Scan(&rol); err != nil {
			return err
		}
		if rol != "recepcion" && rol != "admin" {
			return errForbidden
		}
		// Foto del "antes" para la auditoría
		if err := tx.QueryRowContext(r.Context(), `
			SELECT e.codigo_causa, p.fecha_presentacion
			  FROM presentaciones p JOIN expedientes e ON e.id = p.expediente_id
			 WHERE p.id=$1 AND p.eliminado=false`, pid).Scan(&causa, &fecha); err != nil {
			return err
		}
		_, err := tx.ExecContext(r.Context(), `
			UPDATE presentaciones SET eliminado=true, eliminado_por=$1, eliminado_el=now()
			 WHERE id=$2`, id.UserID, pid)
		return err
	})
	if errors.Is(err, errForbidden) {
		http.Error(w, "prohibido", 403)
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "no encontrado", 404) // RLS: un id de otro circuito "no existe"
		return
	}
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.audit.Log(r.Context(), audit.Entry{
		UserID: id.UserID, CircuitID: id.CircuitID, Action: "delete_presentacion",
		Entity: "presentaciones", EntityID: pid, IP: r.RemoteAddr,
		Detail: map[string]any{"causa": causa, "fecha_original": fecha},
	})
	http.Redirect(w, r, "/registros", http.StatusSeeOther)
}
