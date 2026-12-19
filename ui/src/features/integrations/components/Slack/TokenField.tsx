import { productName } from "../../../../shared/lib/product"
const tokensPage = "https://api.slack.com/apps"

/** Slack's app configuration token, so that kam can change the app's settings there. */
export function TokenField({ optional }: { optional?: boolean }) {
    return (
        <label>
            {optional
                ? "App Configuration Refresh Token (optional)"
                : "App Configuration Refresh Token"}
            <input
                name="refreshToken"
                type="password"
                autoComplete="off"
                maxLength={2048}
                placeholder="xoxe-…"
                required={!optional}
            />
            <span className="text-sm text-muted">
                Only needed so {productName} can create or update the app’s settings for you, for
                example when {productName}’s address changes. Make one in{" "}
                <a
                    className="underline"
                    href={tokensPage}
                    target="_blank"
                    rel="noopener noreferrer"
                >
                    Slack’s app settings
                </a>{" "}
                under <strong>Your App Configuration Tokens</strong>, and paste its refresh token.
                Slack makes this token for one workspace, so choose the one the Pilot app is in.
                {productName} keeps it encrypted.
            </span>
        </label>
    )
}
