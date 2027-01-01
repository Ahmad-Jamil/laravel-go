package seeders

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

// The ISO 3166-1 list of 249 officially assigned codes. A phone prefix is the country calling code
// only, so countries that share +1 or +7 repeat it, and territories without a code of their own
// (United States Minor Outlying Islands) use their administrator's.
//
// zone is the IANA zone of the capital. A country with several zones uses its capital's, a territory with
// no capital of its own uses its administrator's, and Antarctica and the uninhabited islands use UTC.
type countrySeed struct{ name, code, phone, zone string }

var countries = []countrySeed{
	{"Afghanistan", "AF", "+93", "Asia/Kabul"}, {"Albania", "AL", "+355", "Europe/Tirane"}, {"Algeria", "DZ", "+213", "Africa/Algiers"},
	{"American Samoa", "AS", "+1", "Pacific/Pago_Pago"}, {"Andorra", "AD", "+376", "Europe/Andorra"}, {"Angola", "AO", "+244", "Africa/Luanda"},
	{"Anguilla", "AI", "+1", "America/Anguilla"}, {"Antarctica", "AQ", "+672", "UTC"}, {"Antigua and Barbuda", "AG", "+1", "America/Antigua"},
	{"Argentina", "AR", "+54", "America/Argentina/Buenos_Aires"}, {"Armenia", "AM", "+374", "Asia/Yerevan"}, {"Aruba", "AW", "+297", "America/Aruba"},
	{"Australia", "AU", "+61", "Australia/Sydney"}, {"Austria", "AT", "+43", "Europe/Vienna"}, {"Azerbaijan", "AZ", "+994", "Asia/Baku"},
	{"Bahamas", "BS", "+1", "America/Nassau"}, {"Bahrain", "BH", "+973", "Asia/Bahrain"}, {"Bangladesh", "BD", "+880", "Asia/Dhaka"},
	{"Barbados", "BB", "+1", "America/Barbados"}, {"Belarus", "BY", "+375", "Europe/Minsk"}, {"Belgium", "BE", "+32", "Europe/Brussels"},
	{"Belize", "BZ", "+501", "America/Belize"}, {"Benin", "BJ", "+229", "Africa/Porto-Novo"}, {"Bermuda", "BM", "+1", "Atlantic/Bermuda"},
	{"Bhutan", "BT", "+975", "Asia/Thimphu"}, {"Bolivia", "BO", "+591", "America/La_Paz"}, {"Bosnia and Herzegovina", "BA", "+387", "Europe/Sarajevo"},
	{"Botswana", "BW", "+267", "Africa/Gaborone"}, {"Bouvet Island", "BV", "+47", "UTC"}, {"Brazil", "BR", "+55", "America/Sao_Paulo"},
	{"British Indian Ocean Territory", "IO", "+246", "Indian/Chagos"}, {"British Virgin Islands", "VG", "+1", "America/Tortola"}, {"Brunei", "BN", "+673", "Asia/Brunei"},
	{"Bulgaria", "BG", "+359", "Europe/Sofia"}, {"Burkina Faso", "BF", "+226", "Africa/Ouagadougou"}, {"Burundi", "BI", "+257", "Africa/Bujumbura"},
	{"Cambodia", "KH", "+855", "Asia/Phnom_Penh"}, {"Cameroon", "CM", "+237", "Africa/Douala"}, {"Canada", "CA", "+1", "America/Toronto"},
	{"Cape Verde", "CV", "+238", "Atlantic/Cape_Verde"}, {"Caribbean Netherlands", "BQ", "+599", "America/Kralendijk"}, {"Cayman Islands", "KY", "+1", "America/Cayman"},
	{"Central African Republic", "CF", "+236", "Africa/Bangui"}, {"Chad", "TD", "+235", "Africa/Ndjamena"}, {"Chile", "CL", "+56", "America/Santiago"},
	{"China", "CN", "+86", "Asia/Shanghai"}, {"Christmas Island", "CX", "+61", "Indian/Christmas"}, {"Cocos (Keeling) Islands", "CC", "+61", "Indian/Cocos"},
	{"Colombia", "CO", "+57", "America/Bogota"}, {"Comoros", "KM", "+269", "Indian/Comoro"}, {"Cook Islands", "CK", "+682", "Pacific/Rarotonga"},
	{"Costa Rica", "CR", "+506", "America/Costa_Rica"}, {"Croatia", "HR", "+385", "Europe/Zagreb"}, {"Cuba", "CU", "+53", "America/Havana"},
	{"Curaçao", "CW", "+599", "America/Curacao"}, {"Cyprus", "CY", "+357", "Asia/Nicosia"}, {"Czechia", "CZ", "+420", "Europe/Prague"},
	{"Côte d’Ivoire", "CI", "+225", "Africa/Abidjan"}, {"Democratic Republic of the Congo", "CD", "+243", "Africa/Kinshasa"}, {"Denmark", "DK", "+45", "Europe/Copenhagen"},
	{"Djibouti", "DJ", "+253", "Africa/Djibouti"}, {"Dominica", "DM", "+1", "America/Dominica"}, {"Dominican Republic", "DO", "+1", "America/Santo_Domingo"},
	{"Ecuador", "EC", "+593", "America/Guayaquil"}, {"Egypt", "EG", "+20", "Africa/Cairo"}, {"El Salvador", "SV", "+503", "America/El_Salvador"},
	{"Equatorial Guinea", "GQ", "+240", "Africa/Malabo"}, {"Eritrea", "ER", "+291", "Africa/Asmara"}, {"Estonia", "EE", "+372", "Europe/Tallinn"},
	{"Eswatini", "SZ", "+268", "Africa/Mbabane"}, {"Ethiopia", "ET", "+251", "Africa/Addis_Ababa"}, {"Falkland Islands", "FK", "+500", "Atlantic/Stanley"},
	{"Faroe Islands", "FO", "+298", "Atlantic/Faroe"}, {"Fiji", "FJ", "+679", "Pacific/Fiji"}, {"Finland", "FI", "+358", "Europe/Helsinki"},
	{"France", "FR", "+33", "Europe/Paris"}, {"French Guiana", "GF", "+594", "America/Cayenne"}, {"French Polynesia", "PF", "+689", "Pacific/Tahiti"},
	{"French Southern Territories", "TF", "+262", "Indian/Kerguelen"}, {"Gabon", "GA", "+241", "Africa/Libreville"}, {"Gambia", "GM", "+220", "Africa/Banjul"},
	{"Georgia", "GE", "+995", "Asia/Tbilisi"}, {"Germany", "DE", "+49", "Europe/Berlin"}, {"Ghana", "GH", "+233", "Africa/Accra"},
	{"Gibraltar", "GI", "+350", "Europe/Gibraltar"}, {"Greece", "GR", "+30", "Europe/Athens"}, {"Greenland", "GL", "+299", "America/Nuuk"},
	{"Grenada", "GD", "+1", "America/Grenada"}, {"Guadeloupe", "GP", "+590", "America/Guadeloupe"}, {"Guam", "GU", "+1", "Pacific/Guam"},
	{"Guatemala", "GT", "+502", "America/Guatemala"}, {"Guernsey", "GG", "+44", "Europe/Guernsey"}, {"Guinea", "GN", "+224", "Africa/Conakry"},
	{"Guinea-Bissau", "GW", "+245", "Africa/Bissau"}, {"Guyana", "GY", "+592", "America/Guyana"}, {"Haiti", "HT", "+509", "America/Port-au-Prince"},
	{"Heard Island and McDonald Islands", "HM", "+672", "UTC"}, {"Honduras", "HN", "+504", "America/Tegucigalpa"}, {"Hong Kong", "HK", "+852", "Asia/Hong_Kong"},
	{"Hungary", "HU", "+36", "Europe/Budapest"}, {"Iceland", "IS", "+354", "Atlantic/Reykjavik"}, {"India", "IN", "+91", "Asia/Kolkata"},
	{"Indonesia", "ID", "+62", "Asia/Jakarta"}, {"Iran", "IR", "+98", "Asia/Tehran"}, {"Iraq", "IQ", "+964", "Asia/Baghdad"},
	{"Ireland", "IE", "+353", "Europe/Dublin"}, {"Isle of Man", "IM", "+44", "Europe/Isle_of_Man"}, {"Israel", "IL", "+972", "Asia/Jerusalem"},
	{"Italy", "IT", "+39", "Europe/Rome"}, {"Jamaica", "JM", "+1", "America/Jamaica"}, {"Japan", "JP", "+81", "Asia/Tokyo"},
	{"Jersey", "JE", "+44", "Europe/Jersey"}, {"Jordan", "JO", "+962", "Asia/Amman"}, {"Kazakhstan", "KZ", "+7", "Asia/Almaty"},
	{"Kenya", "KE", "+254", "Africa/Nairobi"}, {"Kiribati", "KI", "+686", "Pacific/Tarawa"}, {"Kuwait", "KW", "+965", "Asia/Kuwait"},
	{"Kyrgyzstan", "KG", "+996", "Asia/Bishkek"}, {"Laos", "LA", "+856", "Asia/Vientiane"}, {"Latvia", "LV", "+371", "Europe/Riga"},
	{"Lebanon", "LB", "+961", "Asia/Beirut"}, {"Lesotho", "LS", "+266", "Africa/Maseru"}, {"Liberia", "LR", "+231", "Africa/Monrovia"},
	{"Libya", "LY", "+218", "Africa/Tripoli"}, {"Liechtenstein", "LI", "+423", "Europe/Vaduz"}, {"Lithuania", "LT", "+370", "Europe/Vilnius"},
	{"Luxembourg", "LU", "+352", "Europe/Luxembourg"}, {"Macao", "MO", "+853", "Asia/Macau"}, {"Madagascar", "MG", "+261", "Indian/Antananarivo"},
	{"Malawi", "MW", "+265", "Africa/Blantyre"}, {"Malaysia", "MY", "+60", "Asia/Kuala_Lumpur"}, {"Maldives", "MV", "+960", "Indian/Maldives"},
	{"Mali", "ML", "+223", "Africa/Bamako"}, {"Malta", "MT", "+356", "Europe/Malta"}, {"Marshall Islands", "MH", "+692", "Pacific/Majuro"},
	{"Martinique", "MQ", "+596", "America/Martinique"}, {"Mauritania", "MR", "+222", "Africa/Nouakchott"}, {"Mauritius", "MU", "+230", "Indian/Mauritius"},
	{"Mayotte", "YT", "+262", "Indian/Mayotte"}, {"Mexico", "MX", "+52", "America/Mexico_City"}, {"Micronesia", "FM", "+691", "Pacific/Pohnpei"},
	{"Moldova", "MD", "+373", "Europe/Chisinau"}, {"Monaco", "MC", "+377", "Europe/Monaco"}, {"Mongolia", "MN", "+976", "Asia/Ulaanbaatar"},
	{"Montenegro", "ME", "+382", "Europe/Podgorica"}, {"Montserrat", "MS", "+1", "America/Montserrat"}, {"Morocco", "MA", "+212", "Africa/Casablanca"},
	{"Mozambique", "MZ", "+258", "Africa/Maputo"}, {"Myanmar", "MM", "+95", "Asia/Yangon"}, {"Namibia", "NA", "+264", "Africa/Windhoek"},
	{"Nauru", "NR", "+674", "Pacific/Nauru"}, {"Nepal", "NP", "+977", "Asia/Kathmandu"}, {"Netherlands", "NL", "+31", "Europe/Amsterdam"},
	{"New Caledonia", "NC", "+687", "Pacific/Noumea"}, {"New Zealand", "NZ", "+64", "Pacific/Auckland"}, {"Nicaragua", "NI", "+505", "America/Managua"},
	{"Niger", "NE", "+227", "Africa/Niamey"}, {"Nigeria", "NG", "+234", "Africa/Lagos"}, {"Niue", "NU", "+683", "Pacific/Niue"},
	{"Norfolk Island", "NF", "+672", "Pacific/Norfolk"}, {"North Korea", "KP", "+850", "Asia/Pyongyang"}, {"North Macedonia", "MK", "+389", "Europe/Skopje"},
	{"Northern Mariana Islands", "MP", "+1", "Pacific/Saipan"}, {"Norway", "NO", "+47", "Europe/Oslo"}, {"Oman", "OM", "+968", "Asia/Muscat"},
	{"Pakistan", "PK", "+92", "Asia/Karachi"}, {"Palau", "PW", "+680", "Pacific/Palau"}, {"Palestine", "PS", "+970", "Asia/Hebron"},
	{"Panama", "PA", "+507", "America/Panama"}, {"Papua New Guinea", "PG", "+675", "Pacific/Port_Moresby"}, {"Paraguay", "PY", "+595", "America/Asuncion"},
	{"Peru", "PE", "+51", "America/Lima"}, {"Philippines", "PH", "+63", "Asia/Manila"}, {"Pitcairn", "PN", "+870", "Pacific/Pitcairn"},
	{"Poland", "PL", "+48", "Europe/Warsaw"}, {"Portugal", "PT", "+351", "Europe/Lisbon"}, {"Puerto Rico", "PR", "+1", "America/Puerto_Rico"},
	{"Qatar", "QA", "+974", "Asia/Qatar"}, {"Republic of the Congo", "CG", "+242", "Africa/Brazzaville"}, {"Romania", "RO", "+40", "Europe/Bucharest"},
	{"Russia", "RU", "+7", "Europe/Moscow"}, {"Rwanda", "RW", "+250", "Africa/Kigali"}, {"Réunion", "RE", "+262", "Indian/Reunion"},
	{"Saint Barthélemy", "BL", "+590", "America/St_Barthelemy"}, {"Saint Helena", "SH", "+290", "Atlantic/St_Helena"}, {"Saint Kitts and Nevis", "KN", "+1", "America/St_Kitts"},
	{"Saint Lucia", "LC", "+1", "America/St_Lucia"}, {"Saint Martin", "MF", "+590", "America/Marigot"}, {"Saint Pierre and Miquelon", "PM", "+508", "America/Miquelon"},
	{"Saint Vincent and Grenadines", "VC", "+1", "America/St_Vincent"}, {"Samoa", "WS", "+685", "Pacific/Apia"}, {"San Marino", "SM", "+378", "Europe/San_Marino"},
	{"Saudi Arabia", "SA", "+966", "Asia/Riyadh"}, {"Senegal", "SN", "+221", "Africa/Dakar"}, {"Serbia", "RS", "+381", "Europe/Belgrade"},
	{"Seychelles", "SC", "+248", "Indian/Mahe"}, {"Sierra Leone", "SL", "+232", "Africa/Freetown"}, {"Singapore", "SG", "+65", "Asia/Singapore"},
	{"Sint Maarten", "SX", "+1", "America/Lower_Princes"}, {"Slovakia", "SK", "+421", "Europe/Bratislava"}, {"Slovenia", "SI", "+386", "Europe/Ljubljana"},
	{"Solomon Islands", "SB", "+677", "Pacific/Guadalcanal"}, {"Somalia", "SO", "+252", "Africa/Mogadishu"}, {"South Africa", "ZA", "+27", "Africa/Johannesburg"},
	{"South Georgia and South Sandwich Islands", "GS", "+500", "Atlantic/South_Georgia"}, {"South Korea", "KR", "+82", "Asia/Seoul"}, {"South Sudan", "SS", "+211", "Africa/Juba"},
	{"Spain", "ES", "+34", "Europe/Madrid"}, {"Sri Lanka", "LK", "+94", "Asia/Colombo"}, {"Sudan", "SD", "+249", "Africa/Khartoum"},
	{"Suriname", "SR", "+597", "America/Paramaribo"}, {"Svalbard and Jan Mayen", "SJ", "+47", "Arctic/Longyearbyen"}, {"Sweden", "SE", "+46", "Europe/Stockholm"},
	{"Switzerland", "CH", "+41", "Europe/Zurich"}, {"Syria", "SY", "+963", "Asia/Damascus"}, {"São Tomé and Príncipe", "ST", "+239", "Africa/Sao_Tome"},
	{"Taiwan", "TW", "+886", "Asia/Taipei"}, {"Tajikistan", "TJ", "+992", "Asia/Dushanbe"}, {"Tanzania", "TZ", "+255", "Africa/Dar_es_Salaam"},
	{"Thailand", "TH", "+66", "Asia/Bangkok"}, {"Timor-Leste", "TL", "+670", "Asia/Dili"}, {"Togo", "TG", "+228", "Africa/Lome"},
	{"Tokelau", "TK", "+690", "Pacific/Fakaofo"}, {"Tonga", "TO", "+676", "Pacific/Tongatapu"}, {"Trinidad and Tobago", "TT", "+1", "America/Port_of_Spain"},
	{"Tunisia", "TN", "+216", "Africa/Tunis"}, {"Turkey", "TR", "+90", "Europe/Istanbul"}, {"Turkmenistan", "TM", "+993", "Asia/Ashgabat"},
	{"Turks and Caicos Islands", "TC", "+1", "America/Grand_Turk"}, {"Tuvalu", "TV", "+688", "Pacific/Funafuti"}, {"U.S. Virgin Islands", "VI", "+1", "America/St_Thomas"},
	{"Uganda", "UG", "+256", "Africa/Kampala"}, {"Ukraine", "UA", "+380", "Europe/Kyiv"}, {"United Arab Emirates", "AE", "+971", "Asia/Dubai"},
	{"United Kingdom", "GB", "+44", "Europe/London"}, {"United States", "US", "+1", "America/New_York"}, {"United States Minor Outlying Islands", "UM", "+1", "UTC"},
	{"Uruguay", "UY", "+598", "America/Montevideo"}, {"Uzbekistan", "UZ", "+998", "Asia/Tashkent"}, {"Vanuatu", "VU", "+678", "Pacific/Efate"},
	{"Vatican City", "VA", "+39", "Europe/Vatican"}, {"Venezuela", "VE", "+58", "America/Caracas"}, {"Vietnam", "VN", "+84", "Asia/Ho_Chi_Minh"},
	{"Wallis and Futuna", "WF", "+681", "Pacific/Wallis"}, {"Western Sahara", "EH", "+212", "Africa/El_Aaiun"}, {"Yemen", "YE", "+967", "Asia/Aden"},
	{"Zambia", "ZM", "+260", "Africa/Lusaka"}, {"Zimbabwe", "ZW", "+263", "Africa/Harare"}, {"Åland Islands", "AX", "+358", "Europe/Mariehamn"},
}

// countriesSeeder is safe to re-run: existing country codes are left untouched.
func countriesSeeder(ctx context.Context) error {
	rows := make([]string, len(countries))
	args := make([]any, 0, len(countries)*5)
	for i, c := range countries {
		// Only Cyprus starts supported. The row is inserted once, so an admin's later choice is never undone.
		rows[i] = "(?, ?, ?, ?, ?, now(), now())"
		if c.code == "CY" {
			args = append(args, c.name, c.code, c.phone, true, c.zone)
		} else {
			args = append(args, c.name, c.code, c.phone, false, c.zone)
		}
	}

	_, err := db.Exec(ctx,
		"insert ignore into countries (country_name, country_code, phone_extension, supported, timezone, created_at, updated_at) values "+
			strings.Join(rows, ", "),
		args...)
	return err
}

// CapitalTimezones maps each seeded country code to the time zone of its capital.
func CapitalTimezones() map[string]string {
	zones := make(map[string]string, len(countries))
	for _, c := range countries {
		zones[c.code] = c.zone
	}

	return zones
}
