import { HttpErrorResponse } from "@angular/common/http";
import { ComponentFixture, TestBed } from "@angular/core/testing";
import { Subject } from "rxjs";
import { InspectorApi } from "./inspector-api.service";
import { IpInspectorComponent } from "./ip-inspector.component";
import { IPInspection } from "./models";

describe("IpInspectorComponent", () => {
  let fixture: ComponentFixture<IpInspectorComponent>;
  let requests: Subject<IPInspection>[];

  beforeEach(async () => {
    requests = [];
    await TestBed.configureTestingModule({
      imports: [IpInspectorComponent],
      providers: [
        {
          provide: InspectorApi,
          useValue: {
            inspectIP: () => {
              const request = new Subject<IPInspection>();
              requests.push(request);
              return request;
            },
          },
        },
      ],
    }).compileComponents();
    fixture = TestBed.createComponent(IpInspectorComponent);
  });

  it("cancels the previous lookup when selecting a different IP", () => {
    fixture.componentRef.setInput("ip", "192.0.2.1");
    fixture.detectChanges();
    fixture.componentRef.setInput("ip", "192.0.2.2");
    fixture.detectChanges();
    expect(requests[0].observed).toBeFalse();
    requests[1].error(new HttpErrorResponse({ status: 404 }));
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    expect(element.textContent).toContain("No retained data for 192.0.2.2.");
  });

  it("shows observed torrents and activity without claiming confirmed seeding", () => {
    fixture.componentRef.setInput("ip", "192.0.2.1");
    fixture.detectChanges();
    requests[0].next({
      stats: {
        ip: "192.0.2.1",
        hits: 1,
        hits1m: 1,
        hits1h: 1,
        hits24h: 1,
        firstSeen: 1,
        lastSeen: 1,
        events: {},
        ports: {},
        infoHashes: ["abc"],
      },
      torrents: [{ infoHash: "abc", name: "Example torrent" }],
      connections: [
        {
          id: 1,
          time: 1,
          event: "Tracker peer",
          direction: "in",
          source: "tracker",
          protocol: "udp",
          ip: "192.0.2.1",
          port: 6881,
          tracker: "udp://tracker.example",
          infoHash: "abc",
        },
      ],
    });
    fixture.detectChanges();
    const text = (fixture.nativeElement as HTMLElement).textContent ?? "";
    expect(text).toContain("Example torrent");
    expect(text).toContain("udp://tracker.example");
    expect(text).toContain("does not confirm");
  });

  it("appends older activity and torrent associations", () => {
    fixture.componentRef.setInput("ip", "192.0.2.1");
    fixture.detectChanges();
    const stats = {
      ip: "192.0.2.1",
      hits: 2,
      hits1m: 2,
      hits1h: 2,
      hits24h: 2,
      firstSeen: 1,
      lastSeen: 2,
      events: {},
      ports: {},
      infoHashes: [],
    };
    const connection = {
      id: 2,
      time: 2,
      event: "Tracker peer",
      direction: "in" as const,
      source: "tracker" as const,
      protocol: "udp",
      ip: "192.0.2.1",
      port: 1,
    };
    requests[0].next({
      stats,
      torrents: [],
      connections: [connection],
      nextBefore: 2,
    });
    fixture.detectChanges();
    fixture.componentInstance.loadMore();
    requests[1].next({
      stats,
      torrents: [{ infoHash: "older-hash", name: "Older torrent" }],
      connections: [{ ...connection, id: 1 }],
    });
    fixture.detectChanges();
    expect(fixture.componentInstance.inspection?.connections.length).toBe(2);
    expect((fixture.nativeElement as HTMLElement).textContent).toContain(
      "Older torrent",
    );
  });
});
