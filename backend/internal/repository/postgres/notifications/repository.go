package repository_notifications

import (
	"context"
	"time"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/repository"
)

type Repository struct{ tx repository.TxManager }

func NewRepository(tx repository.TxManager) *Repository { return &Repository{tx} }

type notificationRow struct {
	id, kind                                string
	friendship, wish, comment, birthdayUser *core_domain.ID
	birthdayDate                            *string
	created                                 time.Time
	read                                    bool
}

func (r *Repository) Inbox(ctx context.Context, user core_domain.ID) (bool, []core_domain.Notification, error) {
	exec := r.tx.GetExecutor(ctx)
	var enabled bool
	if err := exec.QueryRow(ctx, "SELECT notifications_enabled FROM users WHERE id=$1::text::uuid", user).Scan(&enabled); err != nil {
		return false, nil, err
	}
	rows, err := exec.Query(ctx, `SELECT n.id::text,kind,friendship_id::text,c.wish_id::text,comment_id::text,
 birthday_user_id::text,to_char(birthday_date,'YYYY-MM-DD'),n.created_at,is_read FROM notifications n LEFT JOIN comments c ON c.id=n.comment_id
 WHERE n.user_id=$1::text::uuid ORDER BY n.created_at DESC,n.id`, user)
	if err != nil {
		return false, nil, err
	}
	defer rows.Close()
	items := []core_domain.Notification{}
	for rows.Next() {
		var row notificationRow
		if err := rows.Scan(&row.id, &row.kind, &row.friendship, &row.wish, &row.comment, &row.birthdayUser, &row.birthdayDate, &row.created, &row.read); err != nil {
			return false, nil, err
		}
		items = append(items, core_domain.Notification{ID: core_domain.ID(row.id), Kind: row.kind, FriendshipID: row.friendship, WishID: row.wish, CommentID: row.comment, BirthdayUserID: row.birthdayUser, BirthdayDate: row.birthdayDate, CreatedAt: row.created, IsRead: row.read})
	}
	return enabled, items, rows.Err()
}

func (r *Repository) SetEnabled(ctx context.Context, user core_domain.ID, enabled bool) error {
	_, err := r.tx.GetExecutor(ctx).Exec(ctx, "UPDATE users SET notifications_enabled=$2 WHERE id=$1::text::uuid", user, enabled)
	return err
}

func (r *Repository) MarkRead(ctx context.Context, user, id core_domain.ID) error {
	tag, err := r.tx.GetExecutor(ctx).Exec(ctx, "UPDATE notifications SET is_read=true WHERE user_id=$1::text::uuid AND id=$2::text::uuid", user, id)
	if err == nil && tag.RowsAffected() == 0 {
		return core_domain.ErrNotificationNotFound
	}
	return err
}

func (r *Repository) GenerateBirthdayReminders(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, r.tx.GetTimeout())
	defer cancel()
	_, err := r.tx.GetExecutor(ctx).Exec(ctx, `WITH target AS (SELECT (now() AT TIME ZONE 'UTC')::date + 7 AS day),
 friends AS (SELECT user_id AS recipient,friend_id AS celebrant FROM friendships WHERE status='accepted'
 UNION ALL SELECT friend_id,user_id FROM friendships WHERE status='accepted')
 INSERT INTO notifications(user_id,kind,birthday_user_id,birthday_date)
 SELECT recipient,'birthday',celebrant,day FROM friends JOIN users u ON u.id=recipient JOIN users b ON b.id=celebrant CROSS JOIN target
 WHERE u.notifications_enabled AND to_char(b.birthday,'MM-DD')=to_char(day,'MM-DD')
 ON CONFLICT (user_id,birthday_user_id,birthday_date) DO NOTHING`)
	return err
}
