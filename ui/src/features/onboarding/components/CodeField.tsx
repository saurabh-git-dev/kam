import { productName } from "../../../shared/lib/product"

export function CodeField({
    value,
    onChange,
}: {
    value?: string
    onChange?: (code: string) => void
}) {
    return (
        <label>
            Setup code
            <input
                name="code"
                value={value}
                onChange={onChange && ((event) => onChange(event.target.value))}
                autoComplete="off"
                spellCheck={false}
                aria-describedby="code-help"
                required
                autoFocus
            />
            <small id="code-help" className="font-normal text-muted-foreground">
                {productName} writes it to the server log at every start.
            </small>
        </label>
    )
}
