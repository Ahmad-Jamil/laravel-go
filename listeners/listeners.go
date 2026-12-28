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
	laravel.Listen(TellWaitlistOfCancellation),
	laravel.Listen(TellWaitlistOfMove),
	laravel.Listen(RememberBooked),
	laravel.Listen(RememberBookedByVendor),
	laravel.Listen(RememberRescheduled),
	laravel.Listen(RememberCancelled),
	laravel.Listen(RememberClosed),
	laravel.Listen(RememberReminder),
}
