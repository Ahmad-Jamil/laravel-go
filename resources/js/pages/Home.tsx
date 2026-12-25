import { Link } from '@inertiajs/react';

type User = {
    id: number;
    name: string;
    email: string;
};

type HomeProps = {
    user: User | null;
};

export default function Home({ user }: HomeProps) {
    return (
        <main className="flex min-h-screen flex-col items-center justify-center gap-8 bg-white px-6 text-gray-900 dark:bg-gray-950 dark:text-white">
            <h1 className="text-5xl font-semibold tracking-tight">
                Ahmad
            </h1>

            {user ? (
                <>
                    <p className="text-lg">
                        Welcome, {user.name}!
                    </p>

                    <Link
                        href="/profile"
                        className="rounded-lg bg-indigo-600 px-6 py-3 font-medium text-white transition-colors hover:bg-indigo-500"
                    >
                        Profile
                    </Link>

                    <Link
                        href="/vendor"
                        className="rounded-lg bg-indigo-600 px-6 py-3 font-medium text-white transition-colors hover:bg-indigo-500"
                    >
                        Vendor
                    </Link>

                    <Link
                        href="/logout"
                        method="post"
                        as="button"
                        className="rounded-lg bg-red-600 px-6 py-3 font-medium text-white transition-colors hover:bg-red-500"
                    >
                        Logout
                    </Link>
                </>
            ) : (
                <>
                    <Link
                        href="/register"
                        className="rounded-lg bg-indigo-600 px-6 py-3 font-medium text-white transition-colors hover:bg-indigo-500"
                    >
                        Create account
                    </Link>

                    <Link
                        href="/login"
                        className="rounded-lg bg-indigo-600 px-6 py-3 font-medium text-white transition-colors hover:bg-indigo-500"
                    >
                        Login
                    </Link>
                </>
            )}
        </main>
    );
}