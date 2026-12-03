
import { useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { useDispatch } from "react-redux";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { zodResolver } from "@hookform/resolvers/zod";

import authService from "../../services/authService";
import { setCredentials } from "../../features/auth/authSlice";
import Input from "../../components/common/Input";
import Button from "../../components/common/Button";

const loginSchema = z.object({
  email: z.string().email("Enter a valid email address"),
  password: z.string().min(1, "Password is required"),
});

function Login() {
  const dispatch = useDispatch();
  const navigate = useNavigate();
  const location = useLocation();

  const [serverError, setServerError] = useState("");

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm({
    resolver: zodResolver(loginSchema),
  });

  const onSubmit = async (credentials) => {
    setServerError("");

    try {
      const response = await authService.login(credentials);

      const accessToken = response.access || response.access_token;
      const refreshToken = response.refresh;

      if (!accessToken) {
        throw new Error(
          "The login response did not contain an access token."
        );
      }

      if (!refreshToken) {
        throw new Error(
          "The login response did not contain a refresh token."
        );
      }

      dispatch(
        setCredentials({
          user: response.user || null,
          accessToken,
          refreshToken,
        })
      );

      const destination =
        location.state?.from?.pathname || "/dashboard";

      navigate(destination, { replace: true });
    } catch (error) {
      setServerError(
        error.response?.data?.detail ||
        error.response?.data?.error ||
        error.message ||
        "Login failed. Check your credentials and try again."
      );
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-slate-50 px-4 py-10">
      <div className="w-full max-w-md bg-white rounded-2xl shadow-sm border p-8">

        <h1 className="text-3xl font-bold text-slate-900">
          Welcome back
        </h1>

        <p className="text-slate-500 mt-2 mb-8">
          Sign in to access your wallet.
        </p>

        {location.state?.message && (
          <div className="bg-green-50 text-green-700 p-3 rounded-lg mb-5 text-sm">
            {location.state.message}
          </div>
        )}

        {serverError && (
          <div className="bg-red-50 text-red-700 p-3 rounded-lg mb-5 text-sm">
            {serverError}
          </div>
        )}

        <form onSubmit={handleSubmit(onSubmit)} className="space-y-5">

          <Input
            label="Email address"
            type="email"
            placeholder="you@example.com"
            error={errors.email?.message}
            {...register("email")}
          />

          <Input
            label="Password"
            type="password"
            placeholder="Enter your password"
            error={errors.password?.message}
            {...register("password")}
          />

          <Button type="submit" loading={isSubmitting}>
            Sign in
          </Button>

        </form>

        <p className="text-sm text-center text-slate-500 mt-6">
          Don't have an account?{" "}
          <Link to="/register" className="text-blue-600 font-semibold">
            Create account
          </Link>
        </p>

      </div>
    </div>
  );
}

export default Login;
