import { useId } from "react"
import type { Way } from "./ways"

// A code from the app or an email is six digits: pasted spaces go, and the sixth digit sends the form.
function sixDigits(input: HTMLInputElement, text: string) {
    const digits = text.replace(/\D/g, "").slice(0, 6)
    if (input.value !== digits) input.value = digits
    if (digits.length === 6) input.form?.requestSubmit()
}

const labels: Record<Way, string> = {
    recovery: "Recovery code",
    email: "Code from the email",
    app: "Code from your app",
    passkey: "Code from your app",
}

/** The field for a code of a second step, or a recovery code. */
export function CodeField({ way }: { way: Way }) {
    const id = useId()
    const recovery = way === "recovery"
    return (
        <div>
            <label htmlFor={id}>{labels[way]}</label>
            <input
                id={id}
                key={String(recovery)}
                name="code"
                className="text-center tracking-[0.12em]"
                inputMode={recovery ? "text" : "numeric"}
                autoComplete={recovery ? "off" : "one-time-code"}
                autoCapitalize="none"
                spellCheck={false}
                placeholder={recovery ? "xxxx-xxxx-xxxx-xxxx" : "000000"}
                maxLength={recovery ? 24 : 6}
                pattern={recovery ? undefined : "[0-9]{6}"}
                onPaste={
                    recovery
                        ? undefined
                        : (event) => {
                              event.preventDefault()
                              sixDigits(event.currentTarget, event.clipboardData.getData("text"))
                          }
                }
                onInput={
                    recovery
                        ? undefined
                        : (event) => sixDigits(event.currentTarget, event.currentTarget.value)
                }
                required
                autoFocus
            />
        </div>
    )
}
