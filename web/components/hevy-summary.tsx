"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";

const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_URL ||
  (typeof window !== "undefined" &&
  ["localhost", "127.0.0.1", "::1"].includes(window.location.hostname)
    ? "http://api.localhost:8080"
    : "https://api.andrearcaina.ca");

type WorkoutWeek = {
  startDate: string;
  workouts: number;
  durationSeconds: number;
  volumeLbs: number;
};

type WorkoutSummary = {
  month: string;
  year: number;
  workouts: number;
  durationSeconds: number;
  volumeLbs: number;
  weeklyActivity?: WorkoutWeek[];
  isMock?: boolean;
  recentWorkout?: {
    date: string;
    title: string;
    url: string;
    durationSeconds: number;
    volumeLbs: number;
    sets: number;
    records: number;
  };
};

const weekLabel = new Intl.DateTimeFormat("en-US", {
  month: "numeric",
  day: "numeric",
  timeZone: "UTC",
});

const volumeLabel = new Intl.NumberFormat("en-US", {
  maximumFractionDigits: 0,
});

function formatDuration(seconds: number) {
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  return hours > 0 ? `${hours}h ${minutes}m` : `${minutes}m`;
}

export function HevySummary() {
  const [summary, setSummary] = useState<WorkoutSummary | null>();
  const weeks = summary?.weeklyActivity ?? [];
  const recent = summary?.recentWorkout;
  const maxDuration = Math.max(1, ...weeks.map((week) => week.durationSeconds));

  useEffect(() => {
    const controller = new AbortController();
    fetch(`${API_BASE_URL}/v1/hevy/summary`, { signal: controller.signal })
      .then((response) =>
        response.ok ? response.json() : Promise.reject(response.status),
      )
      .then(setSummary)
      .catch(() => {
        if (!controller.signal.aborted) setSummary(null);
      });
    return () => controller.abort();
  }, []);

  return (
    <div className="activity-hevy flex min-h-[220px] min-w-0 flex-col">
      <div className="flex items-start justify-between gap-4">
        <div>
          <span className="text-lg font-semibold">Workout activity</span>
          {summary?.isMock && (
            <p className="text-xs text-muted-foreground">Demo data</p>
          )}
        </div>
        <Link
          href="https://hevy.com/user/andre331"
          target="_blank"
          rel="noreferrer"
          className="text-xs text-muted-foreground transition-colors hover:text-primary"
        >
          from Hevy ↗
        </Link>
      </div>
      {weeks.length > 0 ? (
        <figure className="mt-5">
          <figcaption className="flex flex-wrap justify-between gap-x-2 text-xs text-muted-foreground">
            <span>Training time · Last 12 weeks</span>
          </figcaption>
          <TooltipProvider delayDuration={100}>
            <ul className="mt-3 grid grid-cols-12 gap-1 sm:gap-2">
              {weeks.map((week, index) => {
                const start = weekLabel.format(new Date(week.startDate));
                const sessions = week.workouts === 1 ? "workout" : "workouts";
                const detail = [
                  formatDuration(week.durationSeconds),
                  `${week.workouts} ${sessions}`,
                  `${volumeLabel.format(week.volumeLbs)} lbs`,
                ].join(" · ");
                return (
                  <li key={week.startDate} className="min-w-0">
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <button
                          type="button"
                          aria-label={`Week of ${start}: ${detail}`}
                          className="flex h-24 w-full cursor-help items-end border-b border-border outline-none focus-visible:ring-2 focus-visible:ring-primary"
                        >
                          <span
                            aria-hidden="true"
                            className="w-full rounded-t-sm bg-primary/75"
                            style={{
                              height: `${(week.durationSeconds / maxDuration) * 100}%`,
                            }}
                          />
                        </button>
                      </TooltipTrigger>
                      <TooltipContent>{detail}</TooltipContent>
                    </Tooltip>
                    {index % 2 === 1 && (
                      <span
                        aria-hidden="true"
                        className="mt-1 block text-center text-[10px] tabular-nums text-muted-foreground"
                      >
                        {start}
                      </span>
                    )}
                  </li>
                );
              })}
            </ul>
          </TooltipProvider>
        </figure>
      ) : (
        <p role="status" className="mt-5 text-sm text-muted-foreground">
          {summary === undefined
            ? "Loading workout activity…"
            : "Workout activity is currently unavailable."}
        </p>
      )}
      {summary && (
        <section className="mt-6" aria-label="Monthly workout totals">
          <h3 className="text-xs text-muted-foreground">
            Current Month Stats ({summary.month.slice(0, 3)} {summary.year})
          </h3>
          <dl className="mt-2 grid grid-cols-3 gap-2">
            {[
              ["Workouts", summary.workouts],
              ["Duration", formatDuration(summary.durationSeconds)],
              ["Volume", `${volumeLabel.format(summary.volumeLbs)} lbs`],
            ].map(([label, value]) => (
              <div key={label} className="flex flex-col-reverse">
                <dt className="text-xs text-muted-foreground">{label}</dt>
                <dd className="text-lg font-semibold tabular-nums">{value}</dd>
              </div>
            ))}
          </dl>
        </section>
      )}
      {recent && (
        <section className="mt-auto pt-6" aria-label="Recent workout">
          <div className="mb-3 flex items-center justify-between gap-3">
            <div className="min-w-0">
              <h3 className="text-xs text-muted-foreground">
                Most Recent Workout ({recent.date})
              </h3>
              {recent.title && (
                <p className="truncate text-base font-semibold">{recent.title}</p>
              )}
            </div>
            <Link
              href={recent.url}
              target="_blank"
              rel="noreferrer"
              className="shrink-0 text-xs text-muted-foreground transition-colors hover:text-primary"
            >
              hevy post ↗
            </Link>
          </div>
          <dl className="grid grid-cols-4 gap-2 text-xs">
            {[
              ["Duration", formatDuration(recent.durationSeconds)],
              ["Volume", `${volumeLabel.format(recent.volumeLbs)} lbs`],
              ["Sets", recent.sets],
              ["Records", recent.records],
            ].map(([label, value]) => (
              <div key={label} className="flex flex-col-reverse">
                <dt className="text-muted-foreground">{label}</dt>
                <dd className="font-medium tabular-nums">{value}</dd>
              </div>
            ))}
          </dl>
        </section>
      )}
    </div>
  );
}
