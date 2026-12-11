// Creates the release tag of the root module, and the same tags of the modules
// in subfolders. Go requires them to be prefixed with the folder,
// for example: v1.1.5 and configloader/awssm/v1.1.5
//
// It can be run again: a tag that is already on the same commit is skipped.
const { execFileSync } = require('child_process')

const ALREADY_EXISTS = 422

module.exports = async ({ github, context, core }, version) => {
  if (!/^v\d+\.\d+\.\d+/.test(version)) {
    throw new Error(`unexpected version: ${version}`)
  }

  const prefixes = execFileSync('git', ['ls-files', 'go.mod', '*/go.mod'], { encoding: 'utf8' })
    .split('\n')
    .filter(Boolean)
    .map((file) => file.slice(0, -'go.mod'.length))

  const { owner, repo } = context.repo
  const sha = context.sha

  for (const prefix of prefixes) {
    const tag = `${prefix}${version}`
    try {
      await github.rest.git.createRef({ owner, repo, ref: `refs/tags/${tag}`, sha })
      core.info(`created ${tag}`)
    } catch (err) {
      if (err.status !== ALREADY_EXISTS) {
        throw err
      }
      const { data } = await github.rest.git.getRef({ owner, repo, ref: `tags/${tag}` })
      let existing = data.object.sha
      if (data.object.type === 'tag') {
        const annotated = await github.rest.git.getTag({ owner, repo, tag_sha: existing })
        existing = annotated.data.object.sha
      }
      if (existing !== sha) {
        throw new Error(`${tag} already exists on ${existing}, expected ${sha}`)
      }
      core.info(`${tag} already exists`)
    }
  }
}
