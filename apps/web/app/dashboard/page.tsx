"use client"

import { useAuth } from "@/hooks/use-auth";
import { useQuery } from "@tanstack/react-query";
import { apiClient } from "@observai/api-client";
import { LayoutDashboard, Plus, Folder, Activity } from "lucide-react";
import { Button } from "@/components/ui/button";
import Link from "next/link";

export default function DashboardPage() {
  const { user } = useAuth();

  const { data: projects, isLoading } = useQuery({
    queryKey: ["projects"],
    queryFn: async () => {
      const res = await apiClient.get("/projects");
      return res.data.data;
    },
  });

  if (isLoading) return <div className="p-8 text-white">Loading...</div>;

  return (
    <div className="min-h-screen bg-slate-950 p-8 text-white">
      <div className="mx-auto max-w-7xl">
        <header className="mb-12 flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold">Welcome back, {user?.name}</h1>
            <p className="text-slate-400">Here's what's happening with your APIs.</p>
          </div>
          <Button asChild>
            <Link href="/projects">
              <Plus className="mr-2 h-4 w-4" /> New Project
            </Link>
          </Button>
        </header>

        <div className="grid grid-cols-1 gap-6 md:grid-cols-3">
          <div className="rounded-xl border border-slate-800 bg-slate-900/50 p-6">
            <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-lg bg-blue-500/10 text-blue-500">
              <Folder />
            </div>
            <h3 className="text-lg font-semibold">Total Projects</h3>
            <p className="text-3xl font-bold">{projects?.length || 0}</p>
          </div>

          <div className="rounded-xl border border-slate-800 bg-slate-900/50 p-6">
            <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-lg bg-green-500/10 text-green-500">
              <Activity />
            </div>
            <h3 className="text-lg font-semibold">Requests</h3>
            <p className="text-3xl font-bold">0</p>
            <p className="text-xs text-slate-500">Coming Soon</p>
          </div>
        </div>

        <section className="mt-12">
          <h2 className="mb-6 text-xl font-semibold">Recent Projects</h2>
          {projects?.length === 0 ? (
            <div className="rounded-xl border border-dashed border-slate-800 p-12 text-center">
              <p className="text-slate-400">No projects yet. Create your first project to get started.</p>
              <Button variant="outline" className="mt-4" asChild>
                <Link href="/projects">Create Project</Link>
              </Button>
            </div>
          ) : (
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
              {projects?.map((project: any) => (
                <Link
                  key={project.id}
                  href={`/projects/${project.id}`}
                  className="group flex items-center justify-between rounded-xl border border-slate-800 bg-slate-900/30 p-4 transition-colors hover:bg-slate-800/50"
                >
                  <div>
                    <h4 className="font-semibold">{project.name}</h4>
                    <p className="text-sm text-slate-400">{project.description || "No description"}</p>
                  </div>
                  <Folder className="text-slate-600 group-hover:text-blue-500" />
                </Link>
              ))}
            </div>
          )}
        </section>
      </div>
    </div>
  );
}
