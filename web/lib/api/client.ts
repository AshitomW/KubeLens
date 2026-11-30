import { API_ERRORS } from "@/lib/errors";

export class ApiError extends Error {
  status: number;
  causeText?: string;

  constructor(message: string, status: number, causeText?: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.causeText = causeText;
  }
}

export async function fetchJSON<T>(url: string, init?: RequestInit): Promise<T> {
  let res: Response;
  try {
    res = await fetch(url, {
      cache: "no-store",
      ...init,
      headers: {
        "Content-Type": "application/json",
        ...(init?.headers ?? {}),
      },
    });
  } catch {
    throw new ApiError(API_ERRORS.NETWORK_FAILED, 0);
  }

  if (!res.ok) {
    let message: string = API_ERRORS.REQUEST_FAILED;
    let causeText: string | undefined;
    try {
      const payload = (await res.json()) as {
        error?: { message?: string; cause?: string };
      };
      if (payload?.error?.message) message = payload.error.message;
      if (payload?.error?.cause) causeText = payload.error.cause;
    } catch {
      // Keep default centralized error message.
    }
    throw new ApiError(message, res.status, causeText);
  }

  try {
    return (await res.json()) as T;
  } catch {
    throw new ApiError(API_ERRORS.INVALID_JSON, res.status);
  }
}

export function buildQuery(params: Record<string, string | undefined>): string {
  const sp = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v && v !== "all") sp.set(k, v);
  }
  const str = sp.toString();
  return str ? `?${str}` : "";
}

