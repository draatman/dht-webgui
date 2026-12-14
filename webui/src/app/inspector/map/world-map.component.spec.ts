import { provideHttpClient } from "@angular/common/http";
import { provideHttpClientTesting } from "@angular/common/http/testing";
import { TestBed } from "@angular/core/testing";
import { WorldMapComponent } from "./world-map.component";

describe("WorldMapComponent", () => {
  it("emits the IP when a map marker is clicked", () => {
    TestBed.configureTestingModule({
      imports: [WorldMapComponent],
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    const fixture = TestBed.createComponent(WorldMapComponent);
    fixture.componentInstance.pulses = [
      {
        id: 1,
        event: "Tracker peer",
        source: "tracker",
        ip: "192.0.2.1",
        x: 100,
        y: 100,
        time: Date.now(),
      },
    ];
    const emit = spyOn(fixture.componentInstance.ipSelected, "emit");
    fixture.detectChanges();
    const host = fixture.nativeElement as HTMLElement;
    const marker = host.querySelector(".pulse") as SVGElement;
    marker.dispatchEvent(new MouseEvent("click"));
    expect(emit).toHaveBeenCalledOnceWith("192.0.2.1");
    fixture.destroy();
  });
});
