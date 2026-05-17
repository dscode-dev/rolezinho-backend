DROP TRIGGER IF EXISTS users_init_counters ON users;
DROP FUNCTION IF EXISTS init_user_counters();
DROP TRIGGER IF EXISTS followers_bump_counters ON followers;
DROP FUNCTION IF EXISTS bump_follower_counters();
DROP TABLE IF EXISTS user_counters;
DROP TABLE IF EXISTS followers;
