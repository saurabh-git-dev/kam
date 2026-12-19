import { Badge, Button } from "@kam/ui"
import { KeyRound } from "@kam/ui/icons"
import { confirm } from "../../shared/lib/confirm"
import { ErrorText } from "../../shared/components/ErrorText"
import { FoldBox } from "./components/FoldBox"
import { signInMark } from "../../providers/registry"
import { useMyProviders } from "./hooks/useMyProviders"
import { joinedResult, linkResult, proveResult, proveResults } from "./linking"
import { ProofDialog } from "./ProofDialog"
import { List, Row, RowText } from "../settings/SettingsParts"

export { LinkRequired } from "./LinkRequired"

/** The providers that this account signs in with, and a password for an account that came through one. */
export function MyProviders() {
    const state = useMyProviders()
    const { linked, link, unlink, password, proof } = state
    if (linked.error) return <ErrorText error={linked.error} />
    const data = linked.data
    if (!data || (!data.available.length && !data.providers.length)) return null
    const unlinked = data.available.filter(
        (one) => !data.providers.some((mine) => mine.id === one.id),
    )
    const outcome = linkResult() ?? joinedResult(data.providers) ?? proveResults[proveResult()]
    const onlyWay = !data.password && data.providers.filter((one) => one.enabled).length < 2
    const error = proof.asking ? unlink.error : (unlink.error ?? password.error ?? link.error)
    // Why a provider can't be unlinked now.
    const kept = (one: (typeof data.providers)[number]) => {
        if (!one.enabled) return undefined
        if (one.required) return "Everyone has to link this provider."
        if (onlyWay) return "Your only way to sign in. Set a password first."
        return undefined
    }
    return (
        <FoldBox
            title="Ways to sign in"
            about="Link a provider to sign in with it."
            badges={
                <>
                    {data.providers.map((one) => (
                        <Badge key={one.id} variant="secondary">
                            {one.name}
                        </Badge>
                    ))}
                    {data.password && <Badge variant="secondary">Password</Badge>}
                </>
            }
        >
            {outcome && (
                <p role="status" className="text-sm">
                    {outcome}
                </p>
            )}
            <List label="Ways to sign in">
                {data.providers.map((one) => {
                    const Mark = signInMark(one.kind)
                    const reason = kept(one)
                    return (
                        <Row key={one.id}>
                            <Mark size={16} />
                            <RowText
                                title={one.name}
                                about={reason ?? (one.account && "Signed in as " + one.account)}
                            />
                            {!one.enabled && <Badge variant="outline">Off for now</Badge>}
                            {one.required && one.enabled && (
                                <Badge variant="outline">Required</Badge>
                            )}
                            <Button
                                variant="outline"
                                size="sm"
                                disabled={unlink.isPending || !!reason}
                                onClick={() =>
                                    confirm(
                                        {
                                            title: "Unlink " + one.name + "?",
                                            about: "You can’t sign in with it any more, until someone links it again.",
                                            action: "Unlink",
                                            danger: true,
                                        },
                                        () => unlink.mutate(one.id),
                                    )
                                }
                            >
                                Unlink
                            </Button>
                        </Row>
                    )
                })}
                {unlinked.map((one) => {
                    const Mark = signInMark(one.kind)
                    return (
                        <Row key={one.id}>
                            <Mark size={16} />
                            <RowText title={one.name} about="Not linked" />
                            {one.required && <Badge variant="outline">Required</Badge>}
                            <Button
                                variant={one.required ? "default" : "outline"}
                                size="sm"
                                disabled={link.isPending}
                                onClick={() => state.startLink(one.id)}
                            >
                                Link
                            </Button>
                        </Row>
                    )
                })}
                {data.passwordLogin && (
                    <Row>
                        <KeyRound size={16} />
                        <RowText title="Password" about={data.password ? "Set" : "Not set"} />
                        {data.passwordAllowed ? (
                            <Button
                                variant="outline"
                                size="sm"
                                disabled={password.isPending}
                                onClick={state.startPassword}
                            >
                                {data.password ? "Change password" : "Set a password"}
                            </Button>
                        ) : (
                            <Badge variant="outline">Disabled</Badge>
                        )}
                    </Row>
                )}
            </List>
            <ErrorText error={error} />
            <ProofDialog proof={proof} why={state.why} onLeave={state.remember} />
        </FoldBox>
    )
}
