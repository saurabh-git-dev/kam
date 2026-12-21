import { Button } from "@kam/ui"
import { AuthPage } from "../../sign-in/AuthPage"
import { ProjectForm } from "../../projects/components/ProjectForm"
import { useProjects } from "../../projects/useProjects"
import type { StepProps } from "../hooks/useSetupStep"
import { Next, Skip } from "./Skip"

export function FirstProject({ steps }: StepProps) {
    const made = useProjects("default").data?.[0]
    // Also for whoever left right after making it.
    if (made)
        return (
            <AuthPage title="First project" about={`${made.name} (${made.key}) is ready.`}>
                <Next steps={steps}>Continue</Next>
            </AuthPage>
        )
    return (
        <AuthPage
            title="First project"
            about="The key is two to six letters. It starts the number of each item, such as WEB-12."
        >
            <ProjectForm workspace="default" onDone={steps.next}>
                {(saving) => (
                    <Button
                        type="submit"
                        size="lg"
                        className="w-full"
                        disabled={saving || steps.busy}
                    >
                        Create project
                    </Button>
                )}
            </ProjectForm>
            <Skip steps={steps} />
        </AuthPage>
    )
}
