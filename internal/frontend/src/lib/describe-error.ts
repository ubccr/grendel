import type { HttpError } from "@/client/types.gen";

export type ErrorKind = "unreachable" | "forbidden" | "not-found" | "http" | "bug";

export type DescribedError = {
  kind: ErrorKind;
  title: string;
  message: string;
  details: string;
};

// the API client's error interceptor throws this in place of the TypeError fetch throws when no response came back at all
export class UnreachableError extends Error {
  readonly fetchError: unknown;
  constructor(fetchError: unknown) {
    super("Grendel didn't respond");
    this.name = "UnreachableError";
    this.fetchError = fetchError;
  }
}

// the API client throws the response's parsed body, so an API error arrives as a plain object, not an Error
function httpError(error: unknown): HttpError | undefined {
  if (typeof error !== "object" || error === null || error instanceof Error) return undefined;
  return error as HttpError;
}

// a proxy in front of grendeld answers 502, 503 or 504 when grendeld is down or too slow
export function isUnreachable(error: unknown) {
  if (error instanceof UnreachableError) return true;
  const status = httpError(error)?.status;
  return status === 502 || status === 503 || status === 504;
}

// JSON.stringify writes an Error as {}, so its name, message and stack are spelled out
function detailsOf(error: unknown): string {
  if (error instanceof UnreachableError) return detailsOf(error.fetchError);
  if (error instanceof Error) return error.stack || `${error.name}: ${error.message}`;
  if (typeof error === "string") return error;
  try {
    return JSON.stringify(error, null, 2) ?? String(error);
  } catch {
    return String(error);
  }
}

export function describeError(error: unknown): DescribedError {
  const details = detailsOf(error);

  if (isUnreachable(error))
    return {
      kind: "unreachable",
      title: "Grendel didn't respond",
      message: "Check that grendeld is running, then try again.",
      details,
    };

  const e = httpError(error);
  if (!e) {
    const message = error instanceof Error ? error.message : "";
    return {
      kind: "bug",
      title: "This page failed to show",
      message: `The web UI ran into a problem${message ? `: ${message}` : "."} Try again, and if it keeps happening, report it with the details below.`,
      details,
    };
  }

  switch (e.status) {
    case 403:
      return {
        kind: "forbidden",
        title: "You can't open this page",
        message: e.detail || "Ask an administrator for access.",
        details,
      };
    case 404:
      return {
        kind: "not-found",
        title: "Not found",
        message: e.detail || "Grendel has no record of what this page shows.",
        details,
      };
  }
  return {
    kind: "http",
    title:
      e.status && e.status < 500
        ? "Grendel refused the request"
        : "Grendel couldn't load this page",
    message: e.detail || e.title || "The server gave no reason.",
    details,
  };
}
