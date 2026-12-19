/** Google asks that its letter keeps its own colours on a sign-in button. */
export function GoogleMark({ size = 16 }: { size?: number }) {
    return (
        <svg
            role="img"
            aria-label="Google"
            viewBox="0 0 48 48"
            width={size}
            height={size}
            className="shrink-0"
        >
            <path
                fill="#4285F4"
                d="M45.1 24.5c0-1.6-.1-3.1-.4-4.5H24v8.5h11.8c-.5 2.8-2.1 5.1-4.4 6.7v5.5h7.1c4.2-3.8 6.6-9.5 6.6-16.2z"
            />
            <path
                fill="#34A853"
                d="M24 46c6 0 11-2 14.5-5.3l-7.1-5.5c-2 1.3-4.5 2.1-7.4 2.1-5.7 0-10.5-3.9-12.3-9H4.4v5.7C8 41.1 15.4 46 24 46z"
            />
            <path
                fill="#FBBC05"
                d="M11.7 28.2a13.2 13.2 0 0 1 0-8.4v-5.7H4.4a22 22 0 0 0 0 19.8l7.3-5.7z"
            />
            <path
                fill="#EA4335"
                d="M24 10.8c3.2 0 6.1 1.1 8.4 3.3l6.3-6.3C34.9 4.2 29.9 2 24 2 15.4 2 8 6.9 4.4 14.1l7.3 5.7c1.8-5.2 6.6-9 12.3-9z"
            />
        </svg>
    )
}
