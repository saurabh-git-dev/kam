/** What went wrong, read out when it appears. Nothing when there is no error. */
export function ErrorText({ error, className }: { error?: Error | null; className?: string }) {
    if (!error) return null
    return (
        <p role="alert" className={className}>
            {error.message}
        </p>
    )
}
