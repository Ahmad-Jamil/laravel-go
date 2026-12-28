package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&Admin{},
	&E2ESeed{},
	&PruneNotifications{},
	&RemindAppointments{},
	&PublishReviews{},
	&RemindReviews{},
	&PruneWaitlist{},
	&RefreshAvailability{},
	&PruneExports{},
}
