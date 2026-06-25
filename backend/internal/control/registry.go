package control

import (
	"context"
	"fmt"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/crypto"
)

// Installation is a registered pg_timetable deployment. The DSN is never
// exposed here; fetch it on demand with InstallationDSN.
type Installation struct {
	ID                int64    `json:"id"`
	Name              string   `json:"name"`
	Slug              string   `json:"slug"`
	Color             string   `json:"color,omitempty"`
	Tags              []string `json:"tags"`
	SchemaName        string   `json:"schema_name"`
	DefaultClientName string   `json:"default_client_name,omitempty"`
	WorkerAPIURL      string   `json:"worker_api_url,omitempty"`
	ReadOnly          bool     `json:"read_only"`
	IsProd            bool     `json:"is_prod"`
	Enabled           bool     `json:"enabled"`
	// EffectiveRole is the caller's role on this installation (global role
	// elevated by any grant). Populated only by the list-for-user handler.
	EffectiveRole string `json:"effective_role,omitempty"`
}

// NewInstallation is the input for registering an installation, including the
// plaintext DSN (encrypted before it is stored).
type NewInstallation struct {
	Name              string
	Slug              string
	Color             string
	Tags              []string
	DSN               string
	SchemaName        string
	DefaultClientName string
	WorkerAPIURL      string
	ReadOnly          bool
	IsProd            bool
	CreatedBy         *int64
}

// CreateInstallation encrypts the DSN and inserts a new installation, returning
// its id.
func (s *Store) CreateInstallation(ctx context.Context, in NewInstallation) (int64, error) {
	cipher, nonce, err := crypto.Encrypt(s.key, []byte(in.DSN))
	if err != nil {
		return 0, fmt.Errorf("encrypt dsn: %w", err)
	}
	tags := in.Tags
	if tags == nil {
		tags = []string{}
	}
	var id int64
	err = s.pool.QueryRow(ctx, `
		INSERT INTO timetable_gui.installation
			(name, slug, color, tags, dsn_cipher, dsn_nonce, schema_name,
			 default_client_name, worker_api_url, read_only, is_prod, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, COALESCE(NULLIF($7, ''), 'timetable'),
			 $8, $9, $10, $11, $12)
		RETURNING id`,
		in.Name, in.Slug, nullStr(in.Color), tags, cipher, nonce, in.SchemaName,
		nullStr(in.DefaultClientName), nullStr(in.WorkerAPIURL), in.ReadOnly, in.IsProd, in.CreatedBy,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert installation: %w", err)
	}
	return id, nil
}

const installationCols = `id, name, slug, COALESCE(color, ''), tags, schema_name,
	COALESCE(default_client_name, ''), COALESCE(worker_api_url, ''), read_only, is_prod, enabled`

func scanInstallation(row interface {
	Scan(...any) error
}) (Installation, error) {
	var i Installation
	err := row.Scan(&i.ID, &i.Name, &i.Slug, &i.Color, &i.Tags, &i.SchemaName,
		&i.DefaultClientName, &i.WorkerAPIURL, &i.ReadOnly, &i.IsProd, &i.Enabled)
	return i, err
}

// ListInstallations returns all registered installations ordered by name.
func (s *Store) ListInstallations(ctx context.Context) ([]Installation, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+installationCols+`
		FROM timetable_gui.installation ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("query installations: %w", err)
	}
	defer rows.Close()

	var out []Installation
	for rows.Next() {
		i, err := scanInstallation(rows)
		if err != nil {
			return nil, fmt.Errorf("scan installation: %w", err)
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// GetInstallation returns one installation by id.
func (s *Store) GetInstallation(ctx context.Context, id int64) (Installation, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+installationCols+`
		FROM timetable_gui.installation WHERE id = $1`, id)
	i, err := scanInstallation(row)
	if err != nil {
		return Installation{}, fmt.Errorf("get installation %d: %w", id, err)
	}
	return i, nil
}

// InstallationDSN decrypts and returns the connection string for an
// installation. Handle the result carefully; it contains credentials.
func (s *Store) InstallationDSN(ctx context.Context, id int64) (string, error) {
	var cipher, nonce []byte
	err := s.pool.QueryRow(ctx,
		`SELECT dsn_cipher, dsn_nonce FROM timetable_gui.installation WHERE id = $1`, id,
	).Scan(&cipher, &nonce)
	if err != nil {
		return "", fmt.Errorf("load dsn %d: %w", id, err)
	}
	plain, err := crypto.Decrypt(s.key, cipher, nonce)
	if err != nil {
		return "", fmt.Errorf("decrypt dsn %d: %w", id, err)
	}
	return string(plain), nil
}

// InstallationUpdate carries optional field updates; a nil field is left as-is.
type InstallationUpdate struct {
	Name              *string
	Color             *string
	Tags              *[]string
	SchemaName        *string
	DefaultClientName *string
	WorkerAPIURL      *string
	ReadOnly          *bool
	IsProd            *bool
	Enabled           *bool
}

// UpdateInstallation applies a partial update (COALESCE: a nil field keeps the
// existing column value).
func (s *Store) UpdateInstallation(ctx context.Context, id int64, u InstallationUpdate) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE timetable_gui.installation SET
			name = COALESCE($2, name),
			color = COALESCE($3, color),
			tags = COALESCE($4, tags),
			schema_name = COALESCE($5, schema_name),
			default_client_name = COALESCE($6, default_client_name),
			worker_api_url = COALESCE($7, worker_api_url),
			read_only = COALESCE($8, read_only),
			is_prod = COALESCE($9, is_prod),
			enabled = COALESCE($10, enabled)
		WHERE id = $1`,
		id, strArg(u.Name), strArg(u.Color), tagsArg(u.Tags), strArg(u.SchemaName),
		strArg(u.DefaultClientName), strArg(u.WorkerAPIURL),
		boolArg(u.ReadOnly), boolArg(u.IsProd), boolArg(u.Enabled),
	)
	if err != nil {
		return fmt.Errorf("update installation %d: %w", id, err)
	}
	return nil
}

// UpdateInstallationDSN re-encrypts and replaces the stored DSN.
func (s *Store) UpdateInstallationDSN(ctx context.Context, id int64, dsn string) error {
	cipher, nonce, err := crypto.Encrypt(s.key, []byte(dsn))
	if err != nil {
		return fmt.Errorf("encrypt dsn: %w", err)
	}
	if _, err := s.pool.Exec(ctx,
		`UPDATE timetable_gui.installation SET dsn_cipher = $2, dsn_nonce = $3 WHERE id = $1`,
		id, cipher, nonce); err != nil {
		return fmt.Errorf("update dsn %d: %w", id, err)
	}
	return nil
}

// DeleteInstallation removes an installation from the registry.
func (s *Store) DeleteInstallation(ctx context.Context, id int64) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM timetable_gui.installation WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete installation %d: %w", id, err)
	}
	return nil
}

func strArg(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

func boolArg(p *bool) any {
	if p == nil {
		return nil
	}
	return *p
}

func tagsArg(p *[]string) any {
	if p == nil {
		return nil
	}
	return *p
}
