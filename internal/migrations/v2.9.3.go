package migrations

import (
	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V2_9_3 grants review of AI suggestions without the rest of AI administration.
// Roles that already manage AI keep that ability. The built-in Agent role can review.
func V2_9_3(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf) error {
	_, err := db.Exec(`
		UPDATE roles
		SET permissions = array_append(permissions, 'ai:review_suggestions')
		WHERE NOT ('ai:review_suggestions' = ANY(permissions))
		  AND (
		    'ai:manage' = ANY(permissions)
		    OR name = 'Agent'
		  );
	`)
	return err
}
