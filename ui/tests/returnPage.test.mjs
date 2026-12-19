import assert from "node:assert/strict"
import test from "node:test"
import { returnPage } from "../src/features/integrations/returnPage.ts"

test("a GitHub App install that comes back to the list goes on to the GitHub page", () => {
    assert.equal(
        returnPage("/settings/integrations", "?installation_id=193504299&setup_action=install", ""),
        "/settings/integrations/github?installation_id=193504299&setup_action=install",
    )
    assert.equal(
        returnPage("/settings/integrations/", "?setup_action=update", ""),
        "/settings/integrations/github?setup_action=update",
    )
    assert.equal(
        returnPage("/settings/integrations", "?githubSetup=expired_state", ""),
        "/settings/integrations/github?githubSetup=expired_state",
    )
    assert.equal(
        returnPage("/settings/integrations", "?githubAccount=failed", "#github-account"),
        "/settings/integrations/github?githubAccount=failed#github-account",
    )
})

test("a Slack status goes on to the Slack page", () => {
    assert.equal(
        returnPage("/settings/integrations", "?slackInstall=done", "#slack-install"),
        "/settings/integrations/slack?slackInstall=done#slack-install",
    )
    assert.equal(
        returnPage("/settings/integrations", "", "#slack-account"),
        "/settings/integrations/slack#slack-account",
    )
})

test("the list itself, and the pages of integrations, stay", () => {
    assert.equal(returnPage("/settings/integrations", "", ""), null)
    assert.equal(returnPage("/settings/integrations", "?other=1", ""), null)
    assert.equal(returnPage("/settings/integrations/github", "?installation_id=1", ""), null)
})
