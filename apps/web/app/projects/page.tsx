"use client"

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@observai/api-client";
import { Plus, Trash2, Edit2, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { useState } from "react";
import { z } from "zod";
import { projectSchema } from "@observai/validation";

export default function ProjectsPage() {
  const queryClient = useQueryClient();
  const [isCreating, setIsCreating] = useState(false);
  const [formData, setFormData] = useState({ name: "", description: "" });

  const { data: projects, isLoading } = useQuery({
    queryKey: ["projects"],
    queryFn: async () => {
      const res = await apiClient.get("/projects");
      return res.data.data;
    },
  });

  const createMutation = useMutation({
    mutationFn: (newProject: any) => apiClient.post("/projects", newProject),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["projects"] });
      setIsCreating(false);
      setFormData({ name: "", description: "" });
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => apiClient.delete(`/projects/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["projects"] });
    },
  });

  if (isLoading) return <div className="p-8"><Loader2 className="animate-spin text-blue-500" /></div>;

  return (
    <div className="min-h-screen bg-slate-950 p-8 text-white">
      <div className="mx-auto max-w-5xl">
        <header className="mb-8 flex items-center justify-between">
          <h1 className="text-2xl font-bold">Projects</h1>
          <Button onClick={() => setIsCreating(true)}>
            <Plus className="mr-2 h-4 w-4" /> New Project
          </Button>
        </header>

        {isCreating && (
          <div className="mb-8 rounded-xl border border-slate-800 bg-slate-900/50 p-6">
            <h3 className="mb-4 text-lg font-semibold">Create New Project</h3>
            <div className="space-y-4">
              <input
                placeholder="Project Name"
                className="block w-full rounded-lg border border-slate-700 bg-slate-800 p-2.5 text-white"
                value={formData.name}
                onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              />
              <textarea
                placeholder="Description"
                className="block w-full rounded-lg border border-slate-700 bg-slate-800 p-2.5 text-white"
                value={formData.description}
                onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              />
              <div className="flex gap-2">
                <Button onClick={() => createMutation.mutate(formData)} disabled={createMutation.isPending}>
                  {createMutation.isPending ? "Creating..." : "Create Project"}
                </Button>
                <Button variant="ghost" onClick={() => setIsCreating(false)}>Cancel</Button>
              </div>
            </div>
          </div>
        )}

        <div className="space-y-4">
          {projects?.map((project: any) => (
            <div key={project.id} className="flex items-center justify-between rounded-xl border border-slate-800 bg-slate-900/30 p-6">
              <div>
                <h3 className="text-xl font-semibold">{project.name}</h3>
                <p className="text-slate-400">{project.description}</p>
              </div>
              <div className="flex gap-2">
                <Button variant="ghost" size="icon"><Edit2 className="h-4 w-4" /></Button>
                <Button 
                  variant="ghost" 
                  size="icon" 
                  className="text-red-500 hover:bg-red-500/10 hover:text-red-400"
                  onClick={() => deleteMutation.mutate(project.id)}
                >
                  <Trash2 className="h-4 w-4" />
                </Button>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
