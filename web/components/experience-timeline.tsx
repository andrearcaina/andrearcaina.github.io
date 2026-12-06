import Image from "next/image";
import type { ExperienceItem } from "@/data/types";
import { cn } from "@/lib/utils";

export function ExperienceTimeline({
  items = [],
  className = "",
}: {
  items?: ExperienceItem[];
  className?: string;
}) {
  return (
    <div className={cn("experience-list", className)}>
      {items.map((experience) => (
        <article
          className="experience-row"
          key={`${experience.role}-${experience.company}`}
        >
          <p className="experience-date">
            {experience.date}
            {experience.location && (
              <>
                <br />
                {experience.location}
              </>
            )}
          </p>
          <div>
            <div className="flex items-center gap-3">
              {experience.logo && (
                <Image
                  src={experience.logo}
                  alt=""
                  width={40}
                  height={40}
                  className="size-10 shrink-0 rounded-md bg-muted object-contain"
                />
              )}
              <div>
                <h3 className="experience-role">{experience.role}</h3>
                <span className="experience-company">{experience.company}</span>
              </div>
            </div>
            <p className="experience-description">{experience.description}</p>
            <p className="experience-tech">{experience.tech.join(" · ")}</p>
          </div>
        </article>
      ))}
    </div>
  );
}
