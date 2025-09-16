"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api } from "@/utils/api";
import { useRouter } from "next/navigation"

const loginSchema = z.object({
  username: z.string().min(1, "Username is required"),
  password: z.string().min(1, "Password is required"),
});

type LoginFormData = z.infer<typeof loginSchema>;

export default function Home() {
  const router = useRouter()
  const {
    register,
    handleSubmit,
    formState: { errors, isLoading },
  } = useForm<LoginFormData>({
    resolver: zodResolver(loginSchema),
  });

  const onSubmit = async (data: LoginFormData) => {
    try {
      await api.loginUser(data.username, data.password)
      router.push('/dashboard')
    } catch (err) {
      console.error(err)
    }
  };

  return (
    <div className="min-h-screen" style={{ backgroundColor: '#20252D' }}>
      <div
        className="absolute inset-0"
        style={{
          backgroundImage: `radial-gradient(circle at 20% 80%, rgba(242, 225, 91, 0.1) 0%, transparent 50%), 
                           radial-gradient(circle at 80% 20%, rgba(242, 225, 91, 0.08) 0%, transparent 50%)`,
        }}
      />

      <div className="relative min-h-screen flex items-center justify-center p-6">
        <div className="w-full max-w-sm">
          <div className="mb-12">
            <h1 className="text-2xl font-semibold mb-2 text-white">
              Sign In
            </h1>
            <p className="text-sm text-gray-400">
              Enter your credentials
            </p>
          </div>

          <form onSubmit={handleSubmit(onSubmit)} className="space-y-5">
            <div>
              <input
                id="username"
                type="text"
                placeholder="Username"
                className="w-full h-12 px-4 text-sm text-white placeholder-gray-500 border border-gray-700 focus:outline-none focus:border-[#F2E15B] transition-colors"
                style={{ backgroundColor: '#363F4E' }}
                {...register("username")}
              />
              {errors.username && (
                <p className="mt-1 text-xs" style={{ color: '#F2E15B' }}>
                  {errors.username.message}
                </p>
              )}
            </div>

            <div>
              <input
                id="password"
                type="password"
                placeholder="Password"
                className="w-full h-12 px-4 text-sm text-white placeholder-gray-500 border border-gray-700 focus:outline-none focus:border-[#F2E15B] transition-colors"
                style={{ backgroundColor: '#363F4E' }}
                {...register("password")}
              />
              {errors.password && (
                <p className="mt-1 text-xs" style={{ color: '#F2E15B' }}>
                  {errors.password.message}
                </p>
              )}
            </div>

            <button
              type="submit"
              className="w-full h-12 text-sm font-medium text-black transition-all hover:opacity-90"
              disabled={isLoading}
              style={{ backgroundColor: '#F2E15B' }}
            >
              Continue
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
