-- Keep D1 file blobs tied to existing users for out-of-band user deletion too.
-- The app also explicitly deletes files in DeleteAccount.
DROP TRIGGER IF EXISTS trg_users_delete_cleanup_files;
CREATE TRIGGER trg_users_delete_cleanup_files
AFTER DELETE ON users
BEGIN
  DELETE FROM files WHERE owner_id = OLD.id;
END;
