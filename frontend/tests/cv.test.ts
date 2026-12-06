// Run with `npm test` (Node's built-in runner; Node 23.6+ strips the types).
import { test } from "node:test";
import assert from "node:assert/strict";
import { applyAliases, applyChanges, findTerm, parseCv, stripMarks } from "../src/lib/cv.ts";

const CV = `# Ana Gómez
ana@example.com · Buenos Aires

## Experiencia
### Dev Frontend — Acme (2022-2024)
- Desarrollé un panel en React con Node.js y GitHub Actions.

## Habilidades
- React, Node.js, GitHub, PostgreSQL
- Inglés avanzado

## Educación
Lic. en Sistemas`;

test("findTerm respects whole names", () => {
  assert.equal(findTerm("Usé React.js", "React"), -1);
  assert.equal(findTerm("Usé React.js", "React.js"), 4);
  assert.equal(findTerm("React Native y React", "React"), 15);
  assert.equal(findTerm("Backend en Node.js", "JS"), -1);
  assert.equal(findTerm("ASP.NET Core", ".NET"), -1);
  assert.equal(findTerm("Uso go y Go", "Go"), 9);
  assert.equal(findTerm("CI/CD con GitHub Actions", "GitHub"), -1);
});

test("aliases go next to the mention in the skills section, visibly", () => {
  const out = stripMarks(
    applyAliases(CV, [
      { have: "React", terms: ["React.js", "ReactJS"] },
      { have: "GitHub", terms: ["Git", "Bitbucket"] },
    ]),
  );
  assert.match(out, /- React \(React\.js, ReactJS\), Node\.js, GitHub \(Git, Bitbucket\), PostgreSQL/);
  // The experience bullet is untouched.
  assert.match(out, /panel en React con Node\.js y GitHub Actions\./);
  // Everything added is plain visible text in the CV, nothing hidden.
  assert.equal(out.length, CV.length + " (React.js, ReactJS)".length + " (Git, Bitbucket)".length);
});

test("inserted names are highlighted in the preview", () => {
  const blocks = parseCv(applyAliases(CV, [{ have: "React", terms: ["ReactJS"] }]));
  const skills = blocks.find((b) => b.type === "bullet" && b.runs.some((r) => r.text.includes("PostgreSQL")));
  assert.ok(skills && skills.type === "bullet");
  const changed = skills.runs.filter((r) => r.changed).map((r) => r.text);
  assert.deepEqual(changed, [" (ReactJS)"]);
});

test("falls back to the first mention when there is no skills section", () => {
  const cv = "# Ana\n\n## Experiencia\n- Panel en React.js y Git";
  const out = stripMarks(applyAliases(cv, [{ have: "React.js", terms: ["React", "ReactJS"] }]));
  assert.equal(out, "# Ana\n\n## Experiencia\n- Panel en React.js (React, ReactJS) y Git");
});

test("names whose anchor was rewritten away go to an extra skills line", () => {
  const { marked } = applyChanges(CV, [{ before: "React, Node.js, GitHub, PostgreSQL", after: "TypeScript, PostgreSQL" }]);
  const out = stripMarks(applyAliases(marked, [{ have: "GitHub", terms: ["Git"] }]));
  // GitHub still appears in Experience as "GitHub Actions" only, which is
  // another product, so the alias falls back to a visible line.
  assert.match(out, /- Inglés avanzado\n- \*\*También:\*\* Git\n\n## Educación/);
});

test("aliases inside an accepted rewrite do not nest marks", () => {
  const { marked } = applyChanges(CV, [{ before: "React, Node.js, GitHub, PostgreSQL", after: "React, Node.js, PostgreSQL" }]);
  const out = applyAliases(marked, [{ have: "React", terms: ["ReactJS"] }]);
  assert.equal((out.match(/\u0001/g) ?? []).length, 1);
  assert.match(stripMarks(out), /- React \(ReactJS\), Node\.js, PostgreSQL/);
});

test("no aliases leaves the CV unchanged", () => {
  assert.equal(applyAliases(CV, []), CV);
  assert.equal(applyAliases(CV, [{ have: "React", terms: [] }]), CV);
});
