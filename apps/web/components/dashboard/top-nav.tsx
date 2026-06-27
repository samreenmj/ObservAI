"use client"

import { useAuth } from "@/hooks/use-auth";
import { Button } from "@/components/ui/button";
import { LogOut, User, Settings, Folder } from "lucide-react";
import Link from "next/link";

export function TopNav() {
  const { logout, user } = useAuth();

  return (
    <nav className="border-b border-slate-800 bg-slate-900/50 backdrop-blur-xl">
      <div className="mx-auto flex h-16 max-w-7xl items-center justify-between px-8">
        <div className="flex items-center gap-8">
          <Link href="/dashboard" className="text-xl font-bold text-white">ObservAI</Link>
          <div className="hidden space-x-4 md:flex">
            <Link href="/dashboard" className="text-sm font-medium text-slate-300 hover:text-white">Overview</Link>
            <Link href="/projects" className="text-sm font-medium text-slate-300 hover:text-white">Projects</Link>
          </div>
        </div>

        <div className="flex items-center gap-4">
          <span className="text-sm text-slate-400">{user?.email}</span>
          <Button variant="ghost" size="icon" onClick={logout}>
            <LogOut className="h-4 w-4 text-slate-400 hover:text-red-500" />
          </Button>
        </div>
      </div>
    </nav>
  );
}
