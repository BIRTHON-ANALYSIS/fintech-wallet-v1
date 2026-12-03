import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { zodResolver } from "@hookform/resolvers/zod";

import authService from "../../services/authService";
import Input from "../../components/common/Input";
import Button from "../../components/common/Button";

const registrationSchema = z
  .object({
    first_name: z.string().min(2, "Enter your first name"),
    last_name: z.string().min(2, "Enter your last name"),
    email: z.string().email("Enter a valid email address"),
    password: z.string().min(8, "Password must contain at least 8 characters"),
    confirm_password: z.string(),
  })
  .refine((data) => data.password === data.confirm_password, {
    message: "Passwords do not match",
    path: ["confirm_password"],
  });

function Register() {
  const navigate = useNavigate();

  const [serverError, setServerError] = useState("");

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm({
    resolver: zodResolver(registrationSchema),
  });

  const onSubmit = async (formData) => {
    setServerError("");

    try {
      const { confirm_password, ...userData } = formData;

      const response = await authService.register(userData);

      navigate("/verify-email", {
        state: {
          email: formData.email,
          message: response.message,
        },
      });
    } catch (error) {
      const data = error.response?.data;

      setServerError(
        typeof data === "string"
          ? data
          : data?.detail ||
            data?.error ||
            "Registration failed. Please try again."
      );
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-slate-50 px-4 py-10">
      <div className="w-full max-w-md bg-white rounded-2xl shadow-sm border p-8">
        <h1 className="text-3xl font-bold text-slate-900">
          Create your account
        </h1>

        <p className="text-slate-500 mt-2 mb-8">
          Get started with your Fintech Wallet.
        </p>

        {serverError && (
          <div className="bg-red-50 text-red-700 p-3 rounded-lg mb-5 text-sm">
            {serverError}
          </div>
        )}

        <form onSubmit={handleSubmit(onSubmit)} className="space-y-5">
          <Input
            label="First name"
            name="first_name"
            placeholder="Your first name"
            error={errors.first_name?.message}
            {...register("first_name")}
          />

          <Input
            label="Last name"
            name="last_name"
            placeholder="Your last name"
            error={errors.last_name?.message}
            {...register("last_name")}
          />

          <Input
            label="Email address"
            name="email"
            type="email"
            placeholder="you@example.com"
            error={errors.email?.message}
            {...register("email")}
          />

          <Input
            label="Password"
            name="password"
            type="password"
            placeholder="Create a password"
            error={errors.password?.message}
            {...register("password")}
          />

          <Input
            label="Confirm password"
            name="confirm_password"
            type="password"
            placeholder="Confirm your password"
            error={errors.confirm_password?.message}
            {...register("confirm_password")}
          />

          <Button type="submit" loading={isSubmitting}>
            Create account
          </Button>
        </form>

        <p className="text-sm text-center text-slate-500 mt-6">
          Already have an account?{" "}
          <Link to="/login" className="text-blue-600 font-semibold">
            Sign in
          </Link>
        </p>
      </div>
    </div>
  );
}

export default Register;