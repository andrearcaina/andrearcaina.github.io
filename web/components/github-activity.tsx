"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { FaGithub } from "react-icons/fa";
import {
  GoRepo,
  GoStar,
  GoGitMerge,
  GoGitPullRequest,
  GoGitPullRequestClosed,
  GoGitPullRequestDraft,
} from "react-icons/go";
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

type ActivityDay = { date: string; count: number; level: number };
type PullRequest = {
  title: string;
  url: string;
  repository: string;
  occurredAt: string;
  state?: "OPEN" | "CLOSED" | "MERGED";
  merged?: boolean;
  isDraft?: boolean;
};
type Activity = {
  total: number;
  days: ActivityDay[];
  pullRequests: PullRequest[];
  openPullRequests?: PullRequest[];
  mergedPullRequests?: PullRequest[];
  popularProjects?: { repository: string; stars: number }[];
};

export function GitHubActivity() {
  const [activity, setActivity] = useState<Activity | null>(null);
  const calendarRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    fetch(`${API_BASE_URL}/v1/github/activity`)
      .then((response) =>
        response.ok ? response.json() : Promise.reject(response.status),
      )
      .then((data: unknown) => {
        if (!data || typeof data !== "object") {
          throw new Error("Invalid GitHub activity response");
        }

        const candidate = data as Partial<Activity>;
        if (typeof candidate.total !== "number" || !Array.isArray(candidate.days)) {
          throw new Error("Incomplete GitHub activity response");
        }

        setActivity({
          total: candidate.total,
          days: candidate.days,
          pullRequests: Array.isArray(candidate.pullRequests)
            ? candidate.pullRequests
            : [],
          openPullRequests: candidate.openPullRequests,
          mergedPullRequests: candidate.mergedPullRequests,
          popularProjects: candidate.popularProjects,
        });
      })
      .catch(() => setActivity(null));
  }, []);

  useEffect(() => {
    if (activity && calendarRef.current) {
      calendarRef.current.scrollLeft = calendarRef.current.scrollWidth;
    }
  }, [activity]);

  if (!activity) {
    return (
      <div
        className="flex h-[108px] items-center justify-center"
        role="status"
        aria-label="Fetching GitHub contributions"
      >
        <span className="animate-pulse text-xs text-muted-foreground">
          fetching GitHub contributions...
        </span>
      </div>
    );
  }

  return (
    <div className="activity-github-layout">
      <div className="min-w-0">
        <div className="mb-3 flex items-center justify-between gap-3">
          <Link
            href="https://github.com/andrearcaina"
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-2 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground"
          >
            <FaGithub className="h-4 w-4" /> GitHub contributions
          </Link>
          <span className="text-xs text-primary">
            {activity.total.toLocaleString()} contributions in the last year
          </span>
        </div>
        <div ref={calendarRef} className="overflow-x-auto pb-1">
          <TooltipProvider delayDuration={100}>
            <div className="grid min-w-[360px] grid-flow-col grid-rows-7 gap-[2px] sm:min-w-[430px] sm:gap-[3px]">
              {activity.days.slice(-371).map((day) => (
                <Tooltip key={day.date}>
                  <TooltipTrigger asChild>
                    <span
                      aria-label={`${day.count} contribution${day.count === 1 ? "" : "s"} on ${day.date}`}
                      role="img"
                      className={`h-[5px] w-[5px] cursor-help rounded-[1px] outline-none ring-primary focus:ring-2 activity-level-${day.level} sm:h-2.5 sm:w-2.5 sm:rounded-[2px]`}
                    />
                  </TooltipTrigger>
                  <TooltipContent>
                    {day.count} contribution
                    {day.count === 1 ? "" : "s"} on {day.date}
                  </TooltipContent>
                </Tooltip>
              ))}
            </div>
          </TooltipProvider>
        </div>
        <div className="mt-2 flex items-center justify-end gap-1 text-[10px] text-muted-foreground">
          <span>Less</span>
          {[0, 1, 2, 3, 4].map((level) => (
            <span
              key={level}
              className={`h-[5px] w-[5px] rounded-[1px] activity-level-${level} sm:h-2.5 sm:w-2.5 sm:rounded-[2px]`}
            />
          ))}
          <span>More</span>
        </div>
        <section className="mt-4" aria-labelledby="popular-codebases-heading">
          <h3 id="popular-codebases-heading" className="mb-2 text-xs font-medium">
            popular codebases i work on
          </h3>
          <ul className="grid grid-cols-2 gap-2">
            {activity.popularProjects?.map(({ repository, stars }) => {
              const name = repository.split("/").at(-1);
              const count = stars.toLocaleString("en-US");
              return (
                <li key={repository} className="min-w-0">
                  <Link
                    href={`https://github.com/${repository}`}
                    target="_blank"
                    rel="noreferrer"
                    aria-label={`${repository}, ${count} stars`}
                    title={`${repository} · ${count} stars`}
                    className="flex min-w-0 items-center gap-2 rounded-md border border-border px-2 py-1.5 text-xs text-muted-foreground transition-colors hover:border-primary hover:text-primary"
                  >
                    <GoRepo aria-hidden="true" className="size-3.5 shrink-0" />
                    <span className="truncate">{name}</span>
                    <span aria-hidden="true" className="ml-auto flex shrink-0 items-center gap-1 text-[10px] tabular-nums">
                      <GoStar className="size-3" /> {count}
                    </span>
                  </Link>
                </li>
              );
            })}
          </ul>
        </section>
      </div>
      <PullRequestList
        title="Open pull requests"
        items={activity.openPullRequests ?? activity.pullRequests.filter((pull) => pull.state === "OPEN")}
        empty="No open pull requests."
      />
      <PullRequestList
        title="Merged pull requests"
        items={activity.mergedPullRequests ?? activity.pullRequests.filter((pull) => pull.merged || pull.state === "MERGED")}
        empty="No merged pull requests."
      />
    </div>
  );
}

function PullRequestList({
  title,
  items,
  empty,
}: {
  title: string;
  items: PullRequest[];
  empty: string;
}) {
  return (
    <section className="min-w-0">
      <h3 className="mb-2 text-xs font-medium">{title}</h3>
      {items.length === 0 ? (
        <p className="text-xs text-muted-foreground">{empty}</p>
      ) : (
        <ul className="space-y-2">
          {items.slice(0, 7).map((pull) => {
            const { Icon, color, label } = pullRequestStatus(pull);
            return (
              <li key={pull.url}>
                <Link
                  href={pull.url}
                  target="_blank"
                  rel="noreferrer"
                  className="flex items-start gap-2 text-xs text-muted-foreground transition-colors hover:text-primary"
                >
                  <span className={`mt-0.5 shrink-0 ${color}`} title={label}>
                    <Icon aria-hidden="true" className="size-3.5" />
                    <span className="sr-only">{label}</span>
                  </span>
                  <span className="min-w-0 break-words">
                    <span className="line-clamp-2">{pull.title}</span>
                    <span className="block truncate text-[10px] text-primary/80">
                      {pull.repository}
                    </span>
                  </span>
                </Link>
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}

function pullRequestStatus(pull: PullRequest) {
  if (pull.merged || pull.state === "MERGED") {
    return { Icon: GoGitMerge, color: "text-purple-400", label: "Merged" };
  }
  if (pull.state === "CLOSED") {
    return { Icon: GoGitPullRequestClosed, color: "text-red-400", label: "Closed" };
  }
  if (pull.isDraft) {
    return { Icon: GoGitPullRequestDraft, color: "text-muted-foreground", label: "Draft" };
  }
  return { Icon: GoGitPullRequest, color: "text-emerald-400", label: "Open" };
}
