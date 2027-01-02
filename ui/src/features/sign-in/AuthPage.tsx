import { createContext, useContext, useId, useState, type FormEvent, type ReactNode } from "react"
import { Button, buttonVariants, FieldError, Progress, Spinner, cn } from "@kam/ui"
import { Eye, EyeOff } from "@kam/ui/icons"
import { AppMark } from "../../shared/components/AppMark"
import { LivelyMark } from "../../shared/lively/LivelyMark"
import { rememberedOwnLogo } from "../../shared/lively/ownLogo"
import { PoweredBy } from "../../shared/components/PoweredBy"

export const quiet = cn("text-center text-sm text-ink-faint hover:underline")

export const bigLink = (variant: "default" | "outline" = "default") =>
    buttonVariants({ variant, size: "lg", className: "w-full" })

// The forms and alerts of every part shown in the frame, also from other features. 16px keeps phones from zooming
// into a field.
const frame = cn(
    "grid w-full max-w-93 gap-4.5 rounded-[14px] border bg-panel px-7 pt-8 pb-7 shadow-[0_12px_40px_#070b1418] max-[400px]:px-5 [&_form]:grid [&_form]:gap-3.5 [&_input:not([type=checkbox],[type=radio])]:px-2.75 [&_input:not([type=checkbox],[type=radio])]:py-2.25 [&_input:not([type=checkbox],[type=radio])]:text-base sm:[&_input:not([type=checkbox],[type=radio])]:text-sm **:[[role=alert]:not([data-slot])]:p-0",
)

/** Where in a row of steps the pages inside are. They show it above their title. */
export const PageStep = createContext<{ step: number; of: number } | null>(null)

export function AuthPage({
    title,
    about,
    children,
}: {
    title: string
    about?: ReactNode
    children: ReactNode
}) {
    const at = useContext(PageStep)
    return (
        <main className="grid min-h-dvh place-items-center bg-[radial-gradient(ellipse_70%_45%_at_50%_0%,color-mix(in_srgb,var(--k-primary-text)_12%,transparent),transparent)] px-4 py-6">
            <div className="grid w-full justify-items-center gap-4">
                <section aria-labelledby="auth-title" className={cn(frame, at && "max-w-110")}>
                    {at && (
                        <Progress
                            value={(at.step / at.of) * 100}
                            aria-label="Setting up"
                            aria-valuetext={`Step ${at.step} of ${at.of}`}
                            className="gap-1.5"
                        >
                            <span className="text-xs text-ink-faint">
                                Step {at.step} of {at.of}
                            </span>
                        </Progress>
                    )}
                    <header className="mb-1 grid justify-items-center gap-1.5 text-center">
                        {rememberedOwnLogo() ? (
                            <AppMark size={44} className="mb-2" />
                        ) : (
                            <LivelyMark
                                size={44}
                                className="mb-2"
                                onShow={{ kind: "sign-in", mood: "wave" }}
                            />
                        )}
                        <h1 id="auth-title" className="text-[19px] font-semibold">
                            {title}
                        </h1>
                        {about && <p className="text-ink-faint">{about}</p>}
                    </header>
                    {children}
                </section>
                <PoweredBy className="opacity-50 transition-opacity focus-within:opacity-100 hover:opacity-100" />
            </div>
        </main>
    )
}

export function PasswordField({
    name = "password",
    label = "Password",
    fresh = false,
}: {
    name?: string
    label?: string
    fresh?: boolean
}) {
    const id = useId()
    const [shown, setShown] = useState(false)
    return (
        <div>
            <label htmlFor={id}>{label}</label>
            <div className="relative">
                <input
                    id={id}
                    name={name}
                    type={shown ? "text" : "password"}
                    autoComplete={fresh ? "new-password" : "current-password"}
                    minLength={fresh ? 12 : undefined}
                    aria-describedby={fresh ? id + "-rule" : undefined}
                    className="pr-10!"
                    required
                />
                <button
                    type="button"
                    aria-label={shown ? "Hide password" : "Show password"}
                    aria-pressed={shown}
                    className="absolute inset-y-0 right-0 mt-1 grid w-9.5 place-items-center text-ink-faint hover:text-ink"
                    onClick={() => setShown(!shown)}
                >
                    {shown ? <EyeOff size={15} /> : <Eye size={15} />}
                </button>
            </div>
            {fresh && (
                <small id={id + "-rule"} className="text-ink-faint">
                    At least 12 characters.
                </small>
            )}
        </div>
    )
}

/** What is wrong with a field the browser checked, in kam's words, or "" when nothing is. */
function problemOf(field: HTMLInputElement) {
    const name = (field.labels?.[0]?.textContent ?? "this field").trim().toLowerCase()
    if (field.validity.valueMissing) return "Enter your " + name + "."
    if (field.validity.tooShort) return "Use at least " + field.minLength + " characters."
    if (field.validity.typeMismatch) return "Enter a valid " + name + "."
    return field.validity.valid ? "" : field.validationMessage
}

const fieldsOf = (form: HTMLFormElement) =>
    [...form.elements].filter((one) => one instanceof HTMLInputElement)

/** A form of the sign-in pages. The browser checks the fields, and kam says what is missing under the form. */
export function AuthForm({
    action,
    busy,
    error,
    children,
    onSubmit,
}: {
    action: string
    busy: boolean
    error?: string
    children: ReactNode
    onSubmit: (fields: Record<string, string>) => void
}) {
    const [problems, setProblems] = useState<string[]>([])
    function check(form: HTMLFormElement) {
        const wrong = fieldsOf(form).filter((field) => problemOf(field))
        for (const field of fieldsOf(form))
            field.toggleAttribute("aria-invalid", wrong.includes(field))
        setProblems(wrong.map(problemOf))
        return wrong
    }
    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        const wrong = check(event.currentTarget)
        if (wrong.length) return wrong[0].focus()
        onSubmit(Object.fromEntries(new FormData(event.currentTarget)) as Record<string, string>)
    }
    return (
        <form
            noValidate
            onSubmit={submit}
            onInput={(event) => problems.length && check(event.currentTarget)}
            className="grid gap-3.5"
        >
            {children}
            {problems.length > 0 && (
                <FieldError>
                    {problems.map((problem) => (
                        <p key={problem}>{problem}</p>
                    ))}
                </FieldError>
            )}
            {error && (
                <p role="alert" className="p-0">
                    {error}
                </p>
            )}
            <Button type="submit" size="lg" className="w-full" disabled={busy}>
                {busy && <Spinner className="size-4" />}
                {action}
            </Button>
        </form>
    )
}
