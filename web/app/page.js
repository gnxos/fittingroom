const GH = "https://github.com/gnxos/fittingroom";

const steps = [
  ["1", "Capture", "Screenshots of your running app at desktop and phone size, light and dark, including the screens behind clicks. A measured audit of fonts, icons, contrast, small buttons, console errors and sideways scrolling."],
  ["2", "Understand", "Claude writes down who it thinks uses your app and how it should feel. You press Keep, Edit or Wrong on each point. Only points you confirm count as facts."],
  ["3", "Design", "Pick a look and preview it on your own screens, redesign one screen, or let it suggest fixes. Apply puts the change on a separate git branch, so you can undo it."],
];

const shots = [
  ["understand.png", "Understand", "What the app is for, who uses it, and what to check.", 1440, 1966],
  ["design-system.png", "Design system", "Suggested looks for your app. Preview shows one beside yours; your files don't change.", 1440, 900],
  ["pin.png", "Pin a change", "Click a screenshot to say what should change, or draw on it.", 1440, 900],
  ["report.png", "Design report", "Everything it found on one page, downloadable as Markdown.", 1440, 2310],
];

const never = [
  ["Never pushes", "Changes go on a new local git branch. Merging or undoing is your call."],
  ["Never starts your app", "You run it, with test data. If it isn't running, capture stops and says so."],
  ["Never reads real data without asking", "Capture stops if a page shows real-looking emails, phone numbers or card numbers."],
  ["Stays on your machine", "The board opens only from your computer. Claude runs with your own login."],
  ["Stays inside one folder", "Everything it writes goes in .fitting-room/. The one exception is applying a look, which asks first and lands on a branch."],
];

const faq = [
  ["Does my code leave my machine?", "Fitting Room runs locally. The board only answers requests from your computer. Claude Code works as it always does, under your own login and settings."],
  ["What does it cost?", "Fitting Room is free (MIT). Jobs that need Claude use your Claude Code plan, and the board shows what each run costs as it goes. The measuring steps, such as the audit and recheck, are run by the tool itself when you use the command line."],
  ["Which apps work?", "Any web app you can run locally. It finds the app running from your project's folder, or you pass its address."],
  ["Can I undo a change?", "Yes. Applied looks live on their own branch. One command, fitting-room apply undo, drops it."],
];

export default function Home() {
  return (
    <>
      <header className="hero">
        <div className="wrap hero-grid">
          <div>
            <p className="tag">Free · open source · runs on your machine</p>
            <h1>Fitting Room</h1>
            <p className="lead">See your web app the way a new visitor does. Then fix it or redesign it, and keep every change on a branch you can undo.</p>
            <p className="sub">A Claude Code plugin. It photographs your running app, measures what is wrong, shows new looks beside yours, and never pushes your code.</p>
            <pre tabIndex={0} className="install">{"/plugin marketplace add gnxos/fittingroom\n/plugin install fitting-room@fittingroom"}</pre>
            <p className="cta">
              <a className="button main" href="#install">Install</a>
              <a className="button" href={GH}>View on GitHub</a>
            </p>
          </div>
          <figure className="shot hero-shot">
            <img src="/img/review.png" width="1440" height="900" alt="The Fitting Room board reviewing a screen: a list of screens on the left, the screenshot in the middle, and what the screen is for on the right." />
          </figure>
        </div>
      </header>

      <main className="wrap">
        <section>
          <h2>How it works</h2>
          <ol className="steps">
            {steps.map(([n, t, d]) => (
              <li key={n}><span className="n">{n}</span><h3>{t}</h3><p>{d}</p></li>
            ))}
          </ol>
        </section>

        <section>
          <h2>See the board</h2>
          <div className="gallery">
            {shots.map(([f, t, d, w, h]) => (
              <figure key={f} className="shot">
                <a href={"/img/" + f}><img src={"/img/" + f} width={w} height={h} alt={t + " screen of the Fitting Room board, full size"} /></a>
                <figcaption><b>{t}.</b> {d}</figcaption>
              </figure>
            ))}
          </div>
        </section>

        <section>
          <h2>Measure first, ask Claude second</h2>
          <p>A program can measure contrast, tap-target size, console errors and layout overflow, so the tool does that and gets the same answer every time. Claude is used for what needs judgement: who your users are, how the app should feel, what to change. You decide what counts. Nothing Claude writes is a fact until you press Keep or Edit.</p>
          <p>It ships with six tests of its own safety rules: app not running, two apps running, personal data blocked, the personal-data flag only when you type it, remote addresses refused, and a clean run.</p>
        </section>

        <section>
          <h2>What it never does</h2>
          <ul className="never">
            {never.map(([t, d]) => (<li key={t}><b>{t}.</b> {d}</li>))}
          </ul>
        </section>

        <section id="install">
          <h2>Install</h2>
          <p>In Claude Code:</p>
          <pre tabIndex={0}>{"/plugin marketplace add gnxos/fittingroom\n/plugin install fitting-room@fittingroom"}</pre>
          <p>Then start your app with test data and run this in its folder:</p>
          <pre tabIndex={0}>{"/fitting-room:fitting-room"}</pre>
          <p>You need Go 1.24 or newer, git, Google Chrome and the <code>claude</code> command. <a href={GH + "/blob/main/COMMANDS.md"}>All commands and options</a>.</p>
        </section>

        <section>
          <h2>Questions</h2>
          <dl className="faq">
            {faq.map(([q, a]) => (<div key={q}><dt>{q}</dt><dd>{a}</dd></div>))}
          </dl>
        </section>
      </main>

      <footer className="wrap foot">
        <p>Fitting Room is open source under the MIT license. <a href={GH}>Source on GitHub</a> · <a href={GH + "/blob/main/COMMANDS.md"}>Commands</a> · <a href={GH + "/issues"}>Report a problem</a></p>
      </footer>
    </>
  );
}
