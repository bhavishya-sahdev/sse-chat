import { redirect } from "next/navigation";
import { apiClient } from "./apiClient";

// Cookie utility functions (since cookieStore might not be available in all contexts)
const setCookie = (name: string, value: string, days: number = 7) => {
  if (typeof document !== "undefined") {
    const expires = new Date();
    expires.setTime(expires.getTime() + days * 24 * 60 * 60 * 1000);
    document.cookie = `${name}=${value};expires=${expires.toUTCString()};path=/;SameSite=Strict;Secure`;
  }
};

export const getCookie = (name: string): string | null => {
  if (typeof document === "undefined") return null;

  const nameEQ = name + "=";
  const ca = document.cookie.split(";");
  for (let i = 0; i < ca.length; i++) {
    let c = ca[i];
    while (c.charAt(0) === " ") c = c.substring(1, c.length);
    if (c.indexOf(nameEQ) === 0) return c.substring(nameEQ.length, c.length);
  }
  return null;
};

const removeCookie = (name: string) => {
  if (typeof document !== "undefined") {
    document.cookie = `${name}=;expires=Thu, 01 Jan 1970 00:00:00 GMT;path=/`;
  }
};

const registerUser = async (username: string, password: string) => {
  try {
    const response = await apiClient.post("/auth/register", {
      username,
      password,
    });

    if (response.data.status === "success" && response.data) {
      setCookie("access_token", response.data.data.access_token);
      setCookie("refresh_token", response.data.data.refresh_token);
      return response.data.data;
    } else {
      throw new Error(response.data.message || "Registration failed");
    }
  } catch (error) {
    if (error instanceof Error) {
      throw new Error(`Registration failed: ${error.message}`);
    }
    throw new Error("Registration failed: Unknown error");
  }
};

const loginUser = async (username: string, password: string) => {
  try {
    const response = await apiClient.post("/auth/login", {
      username,
      password,
    });

    if (response.data.status === "success" && response.data.data) {
      setCookie("access_token", response.data.data.access_token);
      setCookie("refresh_token", response.data.data.refresh_token);
      return response.data.data;
    } else {
      throw new Error(response.data.message || "Login failed");
    }
  } catch (error) {
    if (error instanceof Error) {
      throw new Error(`Login failed: ${error.message}`);
    }
    throw new Error("Login failed: Unknown error");
  }
};

const logoutUser = async (): Promise<void> => {
  try {
    // Call logout endpoint if your backend has one
    await apiClient.post("/auth/logout");
  } catch (error) {
    // Continue with logout even if API call fails
    console.warn("Logout API call failed:", error);
  } finally {
    // Always clear local tokens
    removeCookie("access_token");
    removeCookie("refresh_token");
  }
};

const refershSession = async () => {
  try {
    // Call logout endpoint if your backend has one
    const res = await apiClient.post("/auth/refresh", {
      refresh_token: getCookie("refresh_token"),
    });
    if (res.data.status === "success") {
      setCookie("access_token", res.data.data.access_token);
    } else {
      throw new Error("Failed to refresh access token");
    }
  } catch (error) {
    // Continue with logout even if API call fails
    console.warn("Refresh API call failed:", error);
    // Always clear local tokens
    removeCookie("access_token");
    removeCookie("refresh_token");
    redirect("/");
  }
};

const userDetails = async () => {
  try {
    const accessToken = getCookie("access_token");
    const res = await apiClient.get("/user", {
      headers: {
        Authorization: `Bearer ${accessToken}`,
      },
    });
    if (res.data.status === "success") {
      console.log(res.data);
    } else {
      throw new Error("Failed to get user details");
    }
  } catch (error) {
    // Continue with logout even if API call fails
    console.warn("User details api call failed:", error);
  }
};

const initializeAuth = (): string | null => {
  const token = getCookie("access_token");
  if (token) {
  }
  return token;
};

export const api = {
  registerUser,
  loginUser,
  logoutUser,
  refershSession,
  initializeAuth,
  getCookie,
  setCookie,
  removeCookie,
  userDetails,
};
