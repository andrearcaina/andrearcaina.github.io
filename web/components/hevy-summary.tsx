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
  monthNumber: number;
  workoutDays: number[];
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
    <div className="min-w-0">
      <div className="flex items-start justify-between gap-4">
        {summary?.isMock && (
          <p className="text-xs text-muted-foreground">Demo data</p>
        )}
        <Link
          href="https://hevy.com/user/andre331"
          target="_blank"
          rel="noreferrer"
          className="ml-auto text-xs text-muted-foreground transition-colors hover:text-primary"
        >
          from Hevy ↗
        </Link>
      </div>
      <div className="activity-pair mt-3">
        {summary && (
          <section className="mx-auto w-full max-w-[29rem] min-w-0" aria-label="Monthly workout totals">
            <h3 className="text-center text-xs text-muted-foreground lg:text-sm">
              Current Month Stats ({summary.month.slice(0, 3)} {summary.year})
            </h3>
            <WorkoutCalendar
              month={summary.monthNumber}
              year={summary.year}
              workoutDays={summary.workoutDays}
            />
            <dl className="mt-3 grid grid-cols-3 gap-2 text-center">
              {[
                ["Workouts", summary.workouts],
                ["Duration", formatDuration(summary.durationSeconds)],
                ["Volume", `${volumeLabel.format(summary.volumeLbs)} lbs`],
              ].map(([label, value]) => (
                <div key={label} className="flex flex-col-reverse">
                  <dt className="text-xs text-muted-foreground">{label}</dt>
                  <dd className="text-base font-semibold tabular-nums lg:text-xl">{value}</dd>
                </div>
              ))}
            </dl>
          </section>
        )}
        <div className="mx-auto w-full max-w-[29rem] min-w-0">
          {weeks.length > 0 ? (
            <figure>
              <figcaption className="flex flex-wrap justify-between gap-x-2 text-xs text-muted-foreground lg:text-sm">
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
                              className="flex h-24 w-full cursor-help items-end border-b border-border outline-none focus-visible:ring-2 focus-visible:ring-primary lg:h-[6.75rem]"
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
          {recent && (
            <section className="mt-7" aria-label="Recent workout">
              <div className="mb-2 flex items-center justify-between gap-3">
                <div className="min-w-0">
                  <h3 className="text-xs text-muted-foreground lg:text-sm">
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
              <dl className="grid grid-flow-col auto-cols-auto justify-between gap-2 text-xs">
                {[
                  ["Duration", formatDuration(recent.durationSeconds)],
                  ["Volume", `${volumeLabel.format(recent.volumeLbs)} lbs`],
                  ["Sets", recent.sets],
                  ["Records", recent.records],
                ].map(([label, value]) => (
                  <div key={label} className="flex flex-col-reverse">
                    <dt className="text-muted-foreground">{label}</dt>
                    <dd className="font-medium tabular-nums lg:text-sm">{value}</dd>
                  </div>
                ))}
              </dl>
            </section>
          )}
        </div>
      </div>
    </div>
  );
}


function WorkoutCalendar({
  month,
  year,
  workoutDays,
}: {
  month: number;
  year: number;
  workoutDays: number[];
}) {
  const firstWeekday = new Date(Date.UTC(year, month - 1, 1)).getUTCDay();
  const days = new Date(Date.UTC(year, month, 0)).getUTCDate();
  const trained = new Set(workoutDays);
  const daySize = firstWeekday + days > 35 ? "size-[30px]" : "size-8 lg:size-[34px]";

  return (
    <div className="mt-3 grid grid-cols-7 gap-y-0.5 text-center text-sm">
      {["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"].map((day) => (
        <span key={day} className="pb-1 text-xs text-muted-foreground">
          {day}
        </span>
      ))}
      {Array.from({ length: firstWeekday }, (_, index) => (
        <span key={`empty-${index}`} aria-hidden="true" />
      ))}
      {Array.from({ length: days }, (_, index) => {
        const day = index + 1;
        return (
          <span
            key={day}
            className={`mx-auto grid place-items-center rounded-full ${daySize} ${trained.has(day) ? "bg-primary font-semibold text-primary-foreground" : "text-muted-foreground"}`}
          >
            {day}
            {trained.has(day) && <span className="sr-only">, workout day</span>}
          </span>
        );
      })}
    </div>
  );
}
