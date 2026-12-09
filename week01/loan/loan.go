package loan

// MaxDays is the longest loan period allowed.
const MaxDays = 30

// ValidatePeriod checks if a loan period is valid.
func ValidatePeriod(days int) (bool, string) {
	if days < 0 {
		return false, "period cannot be negative"
	}

	if days == 0 {
		return false, "period must be at least 1 day"
	}

	if days > MaxDays {
		return false, "period is longer than 30 days"
	}

	return true, "ok"
}

func ValidateMembership(months int) (bool, string) {
	if months < 1 {
		return false, "membership must be at least 1 month"
	}

	if months > 12 {
		return false, "membership cannot exceed 12 months"
	}

	return true, "ok"
}
