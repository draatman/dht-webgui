import { mergeNewestById } from "./live-feed";

describe("mergeNewestById", () => {
  it("deduplicates history and live events, orders newest first, and limits rows", () => {
    const current = [
      { id: 3, value: "old" },
      { id: 1, value: "one" },
    ];
    const incoming = [
      { id: 2, value: "two" },
      { id: 3, value: "updated" },
      { id: 4, value: "four" },
    ];

    expect(mergeNewestById(current, incoming, 3)).toEqual([
      { id: 4, value: "four" },
      { id: 3, value: "updated" },
      { id: 2, value: "two" },
    ]);
  });

  it("handles empty inputs and a zero limit", () => {
    expect(mergeNewestById([], [{ id: 1 }], 0)).toEqual([]);
    expect(mergeNewestById([], [], 10)).toEqual([]);
  });
});
