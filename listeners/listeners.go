package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
	laravel.Listen(NotifyBooked),
	laravel.Listen(NotifyRescheduled),
	laravel.Listen(NotifyCancelled),
	laravel.Listen(RemindCustomer),
	laravel.Listen(NotifyClosed),
	laravel.Listen(NotifyBookedByVendor),
	laravel.Listen(NotifyReviewReceived),
	laravel.Listen(NotifyReviewReplied),
	laravel.Listen(RemindToReview),
}
