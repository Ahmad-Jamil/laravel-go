package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&CreateAdmin{},
	&E2ESeed{},
	&PruneNotifications{},
	&RemindAppointments{},
	&ExpireRequests{},
	&PublishReviews{},
	&RemindReviews{},
	&PruneWaitlist{},
	&RefreshAvailability{},
	&PruneExports{},
}
