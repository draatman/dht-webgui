import { HttpErrorResponse } from "@angular/common/http";
import { TestBed } from "@angular/core/testing";
import { of, throwError } from "rxjs";
import { InspectorApi } from "./inspector-api.service";
import { TrackersGeoipComponent } from "./trackers-geoip.component";

describe("TrackersGeoipComponent", () => {
  it("shows loading failures instead of claiming there are no trackers", () => {
    const failure = new HttpErrorResponse({
      status: 500,
      error: { error: "database unavailable" },
    });
    TestBed.configureTestingModule({
      imports: [TrackersGeoipComponent],
      providers: [
        {
          provide: InspectorApi,
          useValue: {
            trackers: () => throwError(() => failure),
            trackerStats: () => throwError(() => failure),
            geoipStatus: () => throwError(() => failure),
          },
        },
      ],
    });
    const fixture = TestBed.createComponent(TrackersGeoipComponent);
    fixture.detectChanges();
    const text = (fixture.nativeElement as HTMLElement).textContent ?? "";
    expect(text).toContain("Could not load trackers: database unavailable");
    expect(text).toContain("Could not load GeoIP status: database unavailable");
    expect(text).not.toContain("No trackers configured yet.");
  });

  it("keeps the import input and reports errors", () => {
    const failure = new HttpErrorResponse({
      status: 500,
      error: { error: "database unavailable" },
    });
    TestBed.configureTestingModule({
      imports: [TrackersGeoipComponent],
      providers: [
        {
          provide: InspectorApi,
          useValue: {
            trackers: () => of({ trackers: [] }),
            trackerStats: () => of({}),
            geoipStatus: () => of({ files: [] }),
            importTrackers: () => throwError(() => failure),
          },
        },
      ],
    });
    const fixture = TestBed.createComponent(TrackersGeoipComponent);
    fixture.detectChanges();
    fixture.componentInstance.bulkText = "udp://tracker.example:1234/announce";
    fixture.componentInstance.importBulk();
    expect(fixture.componentInstance.bulkText).toContain("tracker.example");
    expect(fixture.componentInstance.message).toContain("database unavailable");
  });
});
