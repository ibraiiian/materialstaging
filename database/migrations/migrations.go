package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_11_140500_create_staging_items_table", Run: createStagingItemsTable},
	{Name: "2026_12_11_140501_create_transactions_table", Run: createTransactionsTable},
}
