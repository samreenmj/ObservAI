import { Button } from "@/components/ui/button";
import { Activity, Shield, Zap } from "lucide-react";
import Link from "next/link";

export default function Home() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center p-24 bg-slate-950 text-white">
      <div className="z-10 max-w-5xl w-full items-center justify-between font-mono text-sm flex">
        <p className="fixed left-0 top-0 flex w-full justify-center border-b border-gray-300 bg-gradient-to-b from-zinc-200 pb-6 pt-8 backdrop-blur-2xl dark:border-neutral-800 dark:bg-zinc-800/30 dark:from-inherit lg:static lg:w-auto  lg:rounded-xl lg:border lg:bg-gray-200 lg:p-4 lg:dark:bg-zinc-800/30">
          ObservAI Foundation
        </p>
      </div>

      <div className="relative flex place-items-center py-20">
        <h1 className="text-6xl font-bold tracking-tight text-center">
          Monitor your APIs with <span className="text-blue-500">ObservAI</span>
        </h1>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-8 text-center lg:max-w-5xl lg:w-full">
        <div className="group rounded-lg border border-transparent px-5 py-4 transition-colors hover:border-gray-300 hover:bg-gray-100 hover:dark:border-neutral-700 hover:dark:bg-neutral-800/30">
          <Activity className="mx-auto mb-3" />
          <h2 className={`mb-3 text-2xl font-semibold`}>Real-time Analytics</h2>
          <p className={`m-0 max-w-[30ch] text-sm opacity-50`}>
            Track performance metrics as they happen.
          </p>
        </div>

        <div className="group rounded-lg border border-transparent px-5 py-4 transition-colors hover:border-gray-300 hover:bg-gray-100 hover:dark:border-neutral-700 hover:dark:bg-neutral-800/30">
          <Shield className="mx-auto mb-3" />
          <h2 className={`mb-3 text-2xl font-semibold`}>API Security</h2>
          <p className={`m-0 max-w-[30ch] text-sm opacity-50`}>
            Unified authentication and rate limiting.
          </p>
        </div>

        <div className="group rounded-lg border border-transparent px-5 py-4 transition-colors hover:border-gray-300 hover:bg-gray-100 hover:dark:border-neutral-700 hover:dark:bg-neutral-800/30">
          <Zap className="mx-auto mb-3" />
          <h2 className={`mb-3 text-2xl font-semibold`}>Low Latency</h2>
          <p className={`m-0 max-w-[30ch] text-sm opacity-50`}>
            Built on Go for maximum performance.
          </p>
        </div>
      </div>

      <div className="mt-12 flex gap-4">
        <Button asChild>
          <Link href="/login">Get Started</Link>
        </Button>
        <Button variant="outline" asChild>
          <Link href="https://github.com/ASPCODES/ObservAI">GitHub</Link>
        </Button>
      </div>
    </main>
  );
}
