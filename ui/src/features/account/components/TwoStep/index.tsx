import { Badge, Button } from "@kam/ui"
import { FoldBox } from "../FoldBox"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useTwoStepSettings } from "../../hooks/useTwoStepSettings"
import { TwoStepDialog } from "./TwoStepDialog"
import { WayList } from "./WayList"
import { ways } from "./ways"
import { productName } from "../../../../shared/lib/product"

// The two-step part of someone's security settings: one block that folds open, with whether it is on, the steps that
// are on and whether it is required in its header, and the second steps and recovery codes inside.
export function TwoStepSettings() {
    const state = useTwoStepSettings()
    const { status, prefer } = state
    if (status.isError) return <ErrorText error={status.error} />
    // Without a password of kam, there is no second step here either.
    if (!status.data?.available) return null
    const { data } = status
    const { on, usable, required, recoveryLeft } = data
    return (
        <>
            <FoldBox
                title="Two-step sign-in"
                about={
                    on
                        ? `${productName} asks for one of these after your password.`
                        : "Add one, and your password alone is no longer enough to get in."
                }
                badges={
                    <>
                        {required && <Badge variant="outline">Required</Badge>}
                        {on &&
                            usable.map((kind) => (
                                <Badge key={kind} variant="secondary">
                                    {ways[kind].name}
                                </Badge>
                            ))}
                        <Badge variant={on ? "default" : "outline"}>{on ? "On" : "Off"}</Badge>
                    </>
                }
            >
                <WayList data={data} state={state} />
                <ErrorText error={prefer.error} />
                {on && (
                    <div className="grid gap-2">
                        <p className={recoveryLeft < 3 ? "text-amber-600 dark:text-amber-400" : ""}>
                            {recoveryLeft === 1
                                ? "1 recovery code left."
                                : recoveryLeft + " recovery codes left."}{" "}
                            <span className="text-muted">For when you lost everything else.</span>
                        </p>
                        <div>
                            <Button
                                variant="outline"
                                onClick={() => state.setTodo({ recovery: true })}
                            >
                                Make new codes
                            </Button>
                        </div>
                    </div>
                )}
            </FoldBox>
            <TwoStepDialog data={data} state={state} />
        </>
    )
}
