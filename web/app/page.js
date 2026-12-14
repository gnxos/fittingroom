export default function Home() {
  return (
    <main>
    <h1>Fitting Room</h1>
    <p>A Claude Code plugin that opens a board on your own machine, where you review your web app and redesign it.</p>
    <p><a className="button" href="https://github.com/gnxos/fittingroom">View on GitHub</a></p>

    <h2>What it does</h2>
    <ul>
    <li>Takes desktop and phone screenshots of your running app and audits them.</li>
    <li>Writes down who it thinks uses the app, for you to keep or correct.</li>
    <li>Builds mock-ups of new looks, so you can compare and choose.</li>
    <li>Puts the look you choose on a new git branch. It never pushes.</li>
    </ul>

    <h2>Install</h2>
    <p>In Claude Code:</p>
    <pre tabIndex={0}>{"/plugin marketplace add gnxos/fittingroom\n/plugin install fitting-room@fittingroom"}</pre>
    <p>You need Go 1.24 or newer, git, Google Chrome and the <code>claude</code> command.</p>

    <h2>Use</h2>
    <p>Start your app with test data, then run this in its folder:</p>
    <pre tabIndex={0}>{"/fitting-room:fitting-room"}</pre>
    <p><a href="https://github.com/gnxos/fittingroom/blob/main/COMMANDS.md">All commands and options</a></p>
    </main>
  );
}
