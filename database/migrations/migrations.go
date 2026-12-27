package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_25_115648_create_countries_table", Run: createCountriesTable},
	{Name: "2026_12_25_122335_create_user_last_login_table", Run: createUserLastLoginTable},
	{Name: "2026_12_25_140000_add_country_id_to_users_table", Run: addCountryIDToUsersTable},
	{Name: "2026_12_25_140100_drop_country_from_users_table", Run: dropCountryFromUsersTable},
	{Name: "2026_12_25_150000_create_languages_table", Run: createLanguagesTable},
	{Name: "2026_12_25_150100_create_profiles_table", Run: createProfilesTable},
	{Name: "2026_12_26_100000_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_26_100100_create_vendors_table", Run: createVendorsTable},
	{Name: "2026_12_26_100200_create_vendor_language_table", Run: createVendorLanguageTable},
	{Name: "2026_12_26_120000_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_26_120100_add_profile_and_settings_to_vendors_table", Run: addProfileAndSettingsToVendorsTable},
	{Name: "2026_12_26_120200_create_vendor_services_table", Run: createVendorServicesTable},
	{Name: "2026_12_26_130000_add_availability_to_vendors_table", Run: addAvailabilityToVendorsTable},
	{Name: "2026_12_26_130100_create_vendor_working_hours_table", Run: createVendorWorkingHoursTable},
	{Name: "2026_12_26_130200_create_vendor_days_off_table", Run: createVendorDaysOffTable},
	{Name: "2026_12_26_130300_create_appointments_table", Run: createAppointmentsTable},
	{Name: "2026_12_27_100000_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_27_120000_add_notification_settings_to_vendors_table", Run: addNotificationSettingsToVendorsTable},
	{Name: "2026_12_27_140000_add_reminders_to_appointments_table", Run: addRemindersToAppointmentsTable},
	{Name: "2026_12_27_150000_add_outcomes_to_appointments_table", Run: addOutcomesToAppointmentsTable},
	{Name: "2026_12_28_100000_create_vendor_customers_table", Run: createVendorCustomersTable},
	{Name: "2026_12_29_100000_create_reviews_table", Run: createReviewsTable},
	{Name: "2026_12_30_100000_add_review_moderation_and_ratings", Run: addReviewModerationAndRatings},
}
