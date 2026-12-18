import { describeError, isUnreachable, UnreachableError } from "@/lib/describe-error";
import { describe, expect, it } from "vitest";

describe("describeError", () => {
  it("tells an unreachable grendeld from a page bug", () => {
    const unreachable = describeError(new UnreachableError(new TypeError("Failed to fetch")));
    expect(unreachable.kind).toBe("unreachable");
    expect(unreachable.details).toContain("Failed to fetch");
    expect(describeError({ status: 502, title: "Bad Gateway" }).kind).toBe("unreachable");
    const bug = new TypeError("Cannot read properties of undefined (reading 'network')");
    expect(describeError(bug).kind).toBe("bug");
  });

  it("sorts API errors by status", () => {
    expect(describeError({ status: 403, detail: "This account is disabled." })).toMatchObject({
      kind: "forbidden",
      message: "This account is disabled.",
    });
    expect(describeError({ status: 404, detail: "no such node" })).toMatchObject({
      kind: "not-found",
      message: "no such node",
    });
    expect(describeError({ status: 500, title: "Error" })).toMatchObject({
      kind: "http",
      title: "Grendel couldn't load this page",
      message: "Error",
    });
    expect(describeError({ status: 400, detail: "bad filter" }).title).toBe(
      "Grendel refused the request",
    );
  });

  it("keeps an Error's stack in the details, which JSON would drop", () => {
    const described = describeError(new Error("boom"));
    expect(described.kind).toBe("bug");
    expect(described.message).toContain("boom");
    expect(described.details).toContain("boom");
    expect(described.details).not.toBe("{}");
  });

  it("writes an API error's body into the details", () => {
    expect(JSON.parse(describeError({ status: 500, detail: "db locked" }).details)).toEqual({
      status: 500,
      detail: "db locked",
    });
  });
});

describe("isUnreachable", () => {
  it("is false for an answer from grendeld or a bare TypeError", () => {
    expect(isUnreachable({ status: 500 })).toBe(false);
    expect(isUnreachable(new TypeError("Failed to fetch"))).toBe(false);
  });
});
