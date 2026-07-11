package middleware

// Auth middleware (SPEC §3.3): Authorization: Bearer <token> header'ını
// ft_app_ prefix'ine göre API key / JWT olarak ayırır, user_id'yi context'e enjekte eder.
