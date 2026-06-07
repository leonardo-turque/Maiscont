package repository

import (
	"context"
	"time"

	"maiscont/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type FileRepository struct {
	pool *pgxpool.Pool
}

func NewFileRepository(pool *pgxpool.Pool) *FileRepository {
	return &FileRepository{pool: pool}
}

func (r *FileRepository) Save(ctx context.Context, file domain.ProcessedFile) error {
	if r.pool == nil {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		insert into processed_files (name, kind, content_type, size_bytes, path, created_at)
		values ($1, $2, $3, $4, $5, coalesce($6, now()))
		on conflict (name) do update set
			kind = excluded.kind,
			content_type = excluded.content_type,
			size_bytes = excluded.size_bytes,
			path = excluded.path,
			created_at = excluded.created_at
	`, file.Name, file.Kind, file.ContentType, file.SizeBytes, file.Path, file.CreatedAt)
	return err
}

func (r *FileRepository) List(ctx context.Context) ([]domain.ProcessedFile, error) {
	if r.pool == nil {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, `
		select name, kind, content_type, size_bytes, path, created_at
		from processed_files
		order by created_at desc, name asc
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := make([]domain.ProcessedFile, 0)
	for rows.Next() {
		var file domain.ProcessedFile
		if err := rows.Scan(&file.Name, &file.Kind, &file.ContentType, &file.SizeBytes, &file.Path, &file.CreatedAt); err != nil {
			return nil, err
		}
		file.Date = file.CreatedAt.Format("02/01/2006 15:04:05")
		files = append(files, file)
	}
	return files, rows.Err()
}

func NewFileMetadata(name, kind, contentType, path string, size int64) domain.ProcessedFile {
	now := time.Now()
	return domain.ProcessedFile{
		Name:        name,
		Date:        now.Format("02/01/2006 15:04:05"),
		Kind:        kind,
		ContentType: contentType,
		SizeBytes:   size,
		Path:        path,
		CreatedAt:   now,
	}
}
