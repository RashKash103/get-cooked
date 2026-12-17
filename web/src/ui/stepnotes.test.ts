import { describe, expect, it } from "vitest";
import { parseStepNotes, placeNotes, type StepRef, similarity, stepSource } from "./stepnotes";

const steps = (...srcs: string[]): StepRef[] => srcs.map((src, i) => ({ k: `0.${i}`, src }));
const note = (text: string, src: string, lang = "en") => ({ text, src, lang });

const before = steps(
  "Whisk the eggs and milk in a shallow dish.",
  "Soak the bread 20 seconds a side.",
  "Cook the slices in butter until golden, 3 min a side.",
  "Sprinkle with cinnamon sugar and serve.",
);
const notes = {
  "0.1": note("Used brioche.", before[1]?.src ?? ""),
  "0.2": note("Medium-low on our stove.", before[2]?.src ?? ""),
};

describe("placeNotes", () => {
  it("leaves notes where their steps still are", () => {
    expect(placeNotes(notes, before, "en")).toEqual(notes);
  });

  it("follows steps when one is inserted above", () => {
    const after = steps("Heat the oven to 200°F to keep the toast warm.", ...before.map((s) => s.src));
    const out = placeNotes(notes, after, "en");
    expect(out["0.2"]?.text).toBe("Used brioche.");
    expect(out["0.3"]?.text).toBe("Medium-low on our stove.");
    expect(out["0.1"]).toBeUndefined();
  });

  it("follows steps that are reworded, and updates the snapshot", () => {
    const after = steps(
      before[0]?.src ?? "",
      "Soak the bread 30 seconds a side, until soaked through.",
      before[2]?.src ?? "",
      before[3]?.src ?? "",
    );
    const out = placeNotes(notes, after, "en");
    expect(out["0.1"]).toEqual(note("Used brioche.", "Soak the bread 30 seconds a side, until soaked through."));
  });

  it("sets aside notes whose step is gone, and keeps the rest on theirs", () => {
    const after = steps(before[0]?.src ?? "", before[2]?.src ?? "", before[3]?.src ?? "");
    const out = placeNotes(notes, after, "en");
    expect(out["0.1"]?.text).toBe("Medium-low on our stove.");
    expect(out["?1"]?.text).toBe("Used brioche.");
    expect(Object.keys(out)).toHaveLength(2);
  });

  it("follows steps that swap places", () => {
    const after = steps(before[0]?.src ?? "", before[2]?.src ?? "", before[1]?.src ?? "", before[3]?.src ?? "");
    const out = placeNotes(notes, after, "en");
    expect(out["0.1"]?.text).toBe("Medium-low on our stove.");
    expect(out["0.2"]?.text).toBe("Used brioche.");
  });

  it("keeps a note on a step with an id however much it changes", () => {
    const withID: StepRef[] = [{ k: "#soak", src: "Something else entirely." }];
    const out = placeNotes({ "#soak": note("Used brioche.", "Soak the bread.") }, withID, "en");
    expect(out["#soak"]?.text).toBe("Used brioche.");
  });

  it("follows a step that is given an id", () => {
    const after: StepRef[] = [before[0] as StepRef, { k: "#soak", src: before[1]?.src ?? "" }];
    const out = placeNotes({ "0.1": notes["0.1"] }, after, "en");
    expect(out["#soak"]?.text).toBe("Used brioche.");
  });

  it("picks the nearer of two identical steps", () => {
    const after = steps("Flip.", "Wait.", "Flip.", "Wait.", "Serve.");
    const out = placeNotes({ "0.3": note("Second wait", "Wait.x") }, after, "en");
    // "Wait.x" ≈ "Wait." at 0.1 and 0.3; it stays at 0.3.
    expect(out["0.3"]?.text).toBe("Second wait");
  });

  it("leaves notes from another language and earlier versions where they are", () => {
    const out = placeNotes(
      { "0.0": note("Nota", "Bate los huevos.", "es"), "0.3": { text: "Old" }, "0.9": { text: "Gone" } },
      before,
      "en",
    );
    expect(out["0.0"]).toEqual(note("Nota", "Bate los huevos.", "es"));
    expect(out["0.3"]).toEqual(note("Old", before[3]?.src ?? ""));
    expect(out["?1"]?.text).toBe("Gone");
  });

  it("keeps notes already set aside", () => {
    const out = placeNotes({ "?1": note("Lost", "x") }, before, "en");
    expect(out).toEqual({ "?1": note("Lost", "x") });
  });
});

describe("parseStepNotes", () => {
  it("reads plain text from earlier versions and drops junk", () => {
    expect(parseStepNotes({ "0.1": "Old", "0.2": 5, "0.3": { text: "New", src: "s", lang: "en" } })).toEqual({
      "0.1": { text: "Old" },
      "0.3": { text: "New", src: "s", lang: "en" },
    });
    expect(parseStepNotes(["x"])).toEqual({});
    expect(parseStepNotes(null)).toEqual({});
  });
});

describe("stepSource and similarity", () => {
  it("flattens a template the same whatever the amounts", () => {
    expect(stepSource(["Whisk ", { ing: "eggs", p: ["n", 0.5] }, " well."])).toBe("Whisk eggs n 0.5 well.");
  });
  it("scores alike texts high and unalike low", () => {
    expect(similarity("Soak the bread 20 seconds a side.", "Soak the bread 30 seconds a side.")).toBeGreaterThan(0.8);
    expect(similarity("Soak the bread.", "Sprinkle with sugar and serve.")).toBeLessThan(0.5);
  });
});
