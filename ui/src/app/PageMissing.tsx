import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@kam/ui"
import { FileQuestion } from "@kam/ui/icons"
import { AppLink } from "../shared/components/AppLink"
import { LivelyMark } from "../shared/lively/LivelyMark"

/** An address that is no page of kam, inside the frame so the way back is in view. */
export function PageMissing() {
    return (
        <Empty className="my-12">
            <EmptyHeader>
                <EmptyMedia className="size-8">
                    <LivelyMark
                        size={28}
                        off={<FileQuestion />}
                        onShow={{ kind: "page-missing", mood: "lost" }}
                    />
                </EmptyMedia>
                <EmptyTitle>This page doesn't exist</EmptyTitle>
                <EmptyDescription>
                    The address may be mistyped, or the page has moved.
                </EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
                <AppLink className="text-primary-text hover:underline" href="/projects">
                    Back to Projects
                </AppLink>
            </EmptyContent>
        </Empty>
    )
}
