/** The mark of OpenID Connect: an orange bar inside a grey ring with an arrow. */
export function OpenIDMark({ size = 16 }: { size?: number }) {
    return (
        <svg
            role="img"
            aria-label="OpenID Connect"
            viewBox="0 0 24 24"
            width={size}
            height={size}
            className="inline-block shrink-0 align-[-2px]"
        >
            <path
                fill="none"
                stroke="#9CA3AF"
                strokeWidth="2.8"
                d="M9.4 7.4C4.6 8.1 1.4 10.8 1.4 14c0 3.7 4.5 6.7 10.4 7.3M13.4 7.3c2.4.2 4.6.8 6.3 1.8"
            />
            <path fill="#9CA3AF" d="m23.2 6.4.4 6.2-5.6-2.3z" />
            <path fill="#F7931E" d="M9.4 3.4 13.4 1.4v20.2l-4 2z" />
        </svg>
    )
}
