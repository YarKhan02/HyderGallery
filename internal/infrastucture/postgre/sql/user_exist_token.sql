SELECT EXISTS (
    SELECT 1 FROM sessions
    WHERE token = $1 AND expires_at > NOW()
);
