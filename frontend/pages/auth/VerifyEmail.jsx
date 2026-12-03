
import { useEffect, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";

import authService from "../../services/authService";
import Button from "../../components/common/Button";
import Input from "../../components/common/Input";

function VerifyEmail() {
  const location = useLocation();
  const navigate = useNavigate();

  const [email, setEmail] = useState(location.state?.email || "");
  const [otp, setOtp] = useState("");
  const [error, setError] = useState("");
  const [message, setMessage] = useState(
    location.state?.message || ""
  );
  const [loading, setLoading] = useState(false);
  const [resending, setResending] = useState(false);
  const [countdown, setCountdown] = useState(60);

  useEffect(() => {
    if (countdown <= 0) return;

    const timer = setTimeout(() => {
      setCountdown((current) => current - 1);
    }, 1000);

    return () => clearTimeout(timer);
  }, [countdown]);

  const handleVerify = async (event) => {
    event.preventDefault();
    setError("");
    setMessage("");

    if (!email.trim() || !otp.trim()) {
      setError("Enter your email address and OTP.");
      return;
    }

    setLoading(true);

    try {
      await authService.verifyEmail({
        email: email.trim(),
        otp: otp.trim(),
      });

      navigate("/login", {
        state: {
          message: "Email verified successfully. You can now sign in.",
        },
      });
    } catch (err) {
      const data = err.response?.data;

      setError(
        data?.detail ||
        data?.error ||
        data?.message ||
        "OTP verification failed. Please try again."
      );
    } finally {
      setLoading(false);
    }
  };

  const handleResend = async () => {
    setError("");
    setMessage("");
    setResending(true);

    try {
      const response = await authService.resendOTP({
        email: email.trim(),
      });

      setMessage(
        response.message || "A new verification code has been requested."
      );

      setCountdown(60);
    } catch (err) {
      const data = err.response?.data;

      setError(
        data?.detail ||
        data?.error ||
        data?.message ||
        "Unable to resend OTP. Please try again."
      );
    } finally {
      setResending(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-slate-50 px-4 py-10">
      <div className="w-full max-w-md bg-white border rounded-2xl shadow-sm p-8">

        <div className="text-center mb-8">
          <div className="mx-auto mb-5 w-14 h-14 rounded-full bg-blue-100 text-blue-700 flex items-center justify-center text-2xl">
            ✉
          </div>

          <h1 className="text-2xl font-bold text-slate-900">
            Verify your email
          </h1>

          <p className="text-sm text-slate-500 mt-2">
            Enter the verification code sent to your email address.
          </p>
        </div>

        {error && (
          <div className="bg-red-50 text-red-700 rounded-lg p-3 mb-5 text-sm">
            {error}
          </div>
        )}

        {message && (
          <div className="bg-green-50 text-green-700 rounded-lg p-3 mb-5 text-sm">
            {message}
          </div>
        )}

        <form onSubmit={handleVerify} className="space-y-5">

          <Input
            label="Email address"
            name="email"
            type="email"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            placeholder="Enter your registered email"
            required
          />

          <Input
            label="Verification code"
            name="otp"
            value={otp}
            onChange={(event) => setOtp(event.target.value)}
            placeholder="Enter your OTP"
            required
          />

          <Button type="submit" loading={loading}>
            Verify email
          </Button>

        </form>

        <div className="text-center mt-6">
          {countdown > 0 ? (
            <p className="text-sm text-slate-500">
              Resend available in {countdown}s
            </p>
          ) : (
            <button
              type="button"
              onClick={handleResend}
              disabled={resending || !email.trim()}
              className="text-sm text-blue-600 font-semibold disabled:opacity-50"
            >
              {resending ? "Sending..." : "Resend verification code"}
            </button>
          )}
        </div>

        <p className="text-center text-sm text-slate-500 mt-6">
          Already verified?{" "}
          <Link to="/login" className="text-blue-600 font-semibold">
            Sign in
          </Link>
        </p>

      </div>
    </div>
  );
}

export default VerifyEmail;
