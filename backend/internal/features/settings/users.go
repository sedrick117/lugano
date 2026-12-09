package settings

import (
	"context"
	"fmt"
	"lugano/internal/platform/auth"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var usernameRe = regexp.MustCompile(`^[a-z0-9._-]{3,32}$`)

type User struct {
	ID               int       `json:"id"`
	Usuario          string    `json:"usuario"`
	Nombre           string    `json:"nombre"`
	Rol              string    `json:"rol"`
	PuedeCobroManual bool      `json:"puedeCobroManual"`
	Activo           bool      `json:"activo"`
	CreatedAt        time.Time `json:"creadoEn"`
}

type UserCreateInput struct {
	Usuario          string `json:"usuario"`
	Nombre           string `json:"nombre"`
	Rol              string `json:"rol"`
	PuedeCobroManual bool   `json:"puedeCobroManual"`
	Contrasena       string `json:"contrasena"`
}

type UserUpdateInput struct {
	Nombre           string `json:"nombre"`
	Rol              string `json:"rol"`
	PuedeCobroManual bool   `json:"puedeCobroManual"`
	Activo           bool   `json:"activo"`
	Contrasena       string `json:"contrasena"`
}

func ListUsers(ctx context.Context, pool *pgxpool.Pool) ([]User, error) {
	rows, err := pool.Query(ctx,
		`SELECT id, username, display_name, role, can_register_manual_payment, active, created_at
		 FROM admin_users ORDER BY id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Usuario, &u.Nombre, &u.Rol, &u.PuedeCobroManual, &u.Activo, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func CreateUser(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, in UserCreateInput) (User, error) {
	in.Usuario = strings.ToLower(strings.TrimSpace(in.Usuario))
	in.Nombre = strings.TrimSpace(in.Nombre)
	in.Rol = strings.TrimSpace(in.Rol)
	if !usernameRe.MatchString(in.Usuario) || in.Nombre == "" || utf8.RuneCountInString(in.Nombre) > 80 {
		return User{}, ErrInvalid
	}
	if in.Rol != "dueno" && in.Rol != "recepcion" {
		return User{}, ErrInvalid
	}
	if in.Rol == "dueno" {
		in.PuedeCobroManual = true
	}
	hash, err := auth.HashPassword(in.Contrasena)
	if err != nil {
		return User{}, ErrInvalid
	}

	var u User
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM admin_users WHERE username=$1)`, in.Usuario).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return ErrConflict
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO admin_users(username, display_name, role, can_register_manual_payment, password_hash)
			 VALUES($1, $2, $3, $4, $5)
			 RETURNING id, username, display_name, role, can_register_manual_payment, active, created_at`,
			in.Usuario, in.Nombre, in.Rol, in.PuedeCobroManual, hash,
		).Scan(&u.ID, &u.Usuario, &u.Nombre, &u.Rol, &u.PuedeCobroManual, &u.Activo, &u.CreatedAt); err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "crear_usuario", u.Usuario, u.Rol)
	})
	return u, err
}

func UpdateUser(ctx context.Context, pool *pgxpool.Pool, actor auth.SessionUser, id int, in UserUpdateInput) (User, error) {
	in.Nombre = strings.TrimSpace(in.Nombre)
	in.Rol = strings.TrimSpace(in.Rol)
	if id < 1 || in.Nombre == "" || utf8.RuneCountInString(in.Nombre) > 80 {
		return User{}, ErrInvalid
	}
	if in.Rol != "dueno" && in.Rol != "recepcion" {
		return User{}, ErrInvalid
	}
	if in.Rol == "dueno" {
		in.PuedeCobroManual = true
	}
	var newHash string
	if in.Contrasena != "" {
		var err error
		newHash, err = auth.HashPassword(in.Contrasena)
		if err != nil {
			return User{}, ErrInvalid
		}
	}

	var u User
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var targetUsername string
		err := tx.QueryRow(ctx, `SELECT username FROM admin_users WHERE id=$1 FOR UPDATE`, id).Scan(&targetUsername)
		if err != nil {
			if err == pgx.ErrNoRows {
				return ErrNotFound
			}
			return err
		}
		// Prevent active owner from locking themselves out.
		if targetUsername == actor.Usuario && (!in.Activo || in.Rol != "dueno") {
			return ErrConflict
		}
		if newHash != "" {
			err = tx.QueryRow(ctx,
				`UPDATE admin_users
				 SET display_name=$2, role=$3, can_register_manual_payment=$4, active=$5, password_hash=$6
				 WHERE id=$1
				 RETURNING id, username, display_name, role, can_register_manual_payment, active, created_at`,
				id, in.Nombre, in.Rol, in.PuedeCobroManual, in.Activo, newHash,
			).Scan(&u.ID, &u.Usuario, &u.Nombre, &u.Rol, &u.PuedeCobroManual, &u.Activo, &u.CreatedAt)
		} else {
			err = tx.QueryRow(ctx,
				`UPDATE admin_users
				 SET display_name=$2, role=$3, can_register_manual_payment=$4, active=$5
				 WHERE id=$1
				 RETURNING id, username, display_name, role, can_register_manual_payment, active, created_at`,
				id, in.Nombre, in.Rol, in.PuedeCobroManual, in.Activo,
			).Scan(&u.ID, &u.Usuario, &u.Nombre, &u.Rol, &u.PuedeCobroManual, &u.Activo, &u.CreatedAt)
		}
		if err != nil {
			return err
		}
		return auth.LogOperation(ctx, tx, actor.Usuario, "editar_usuario", u.Usuario, fmt.Sprintf("rol=%s activo=%v cobroManual=%v", u.Rol, u.Activo, u.PuedeCobroManual))
	})
	return u, err
}
