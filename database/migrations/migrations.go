package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2027_01_01_004752_make_users_passwordless_and_add_super_admin", Run: makeUsersPasswordless},
	{Name: "2027_01_01_010000_create_sign_in_codes_table", Run: createSignInCodesTable},
	{Name: "2027_01_01_011810_create_spaces_table", Run: createSpacesTable},
	{Name: "2027_01_01_050000_add_domain_to_spaces_table", Run: addDomainToSpaces},
	{Name: "2027_01_01_070000_create_sign_in_links_table", Run: createSignInLinksTable},
	{Name: "2027_01_01_090000_add_language_to_spaces_table", Run: addLanguageToSpaces},
	{Name: "2027_01_01_090100_create_admin_settings_table", Run: createAdminSettingsTable},
	{Name: "2027_01_01_110000_add_name_to_users_table", Run: addNameToUsers},
	{Name: "2027_01_01_110100_add_language_confirmed_to_places", Run: addLanguageConfirmedToPlaces},
	{Name: "2027_01_02_010000_create_item_types_table", Run: createItemTypesTable},
	{Name: "2027_01_02_010100_create_collections_tables", Run: createCollectionsTables},
	{Name: "2027_01_02_020000_create_admin_sign_ins_table", Run: createAdminSignInsTable},
	{Name: "2027_01_03_010000_create_items_table", Run: createItemsTable},
	{Name: "2027_01_03_020000_add_images_to_items_table", Run: addImagesToItems},
}
