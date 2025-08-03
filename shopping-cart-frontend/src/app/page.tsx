// pages/index.tsx
import Head from "next/head";
import Link from "next/link";

export default function Home() {
  return (
    <>
      <Head>
        <title>Welcome</title>
      </Head>

      <main className="min-h-screen flex flex-col items-center justify-center bg-black gap-6">
        <h1 className="text-4xl font-bold">Welcome to My Shop 🛍️</h1>
        <p className="text-center max-w-md">
          Please login or create a new account to continue.
        </p>

        <div className="flex flex-row gap-6">
          <Link href="/login">
            <button className="bg-blue-600 text-white px-6 py-3 rounded-lg">
              Login
            </button>
          </Link>
          <Link href="/signup">
            <button className="bg-green-600 text-white px-6 py-3 rounded-lg">
              Sign Up
            </button>
          </Link>
        </div>
      </main>
    </>
  );
}
