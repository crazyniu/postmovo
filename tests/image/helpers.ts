import { expect, type APIRequestContext } from "@playwright/test";

export async function registerUser(request: APIRequestContext, email: string) {
  const register = await request.post("/api/v1/auth/register", {
    data: { email, username: email.split("@")[0], password: "password-1234" },
  });
  if (!register.ok()) {
    throw new Error(`registration failed with ${register.status()}: ${await register.text()}`);
  }
  const auth = await register.json();
  expect(auth.token).toBeTruthy();
  return auth as { token: string };
}

export async function createWorkspace(request: APIRequestContext, token: string, name: string) {
  const workspace = await request.post("/api/v1/workspaces", {
    headers: { Authorization: `Bearer ${token}` },
    data: { name },
  });
  if (!workspace.ok()) {
    throw new Error(
      `workspace creation failed with ${workspace.status()}: ${await workspace.text()}`,
    );
  }
  return workspace.json();
}
