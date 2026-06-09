// frontend/src/lib/api.ts
import * as App from "../../wailsjs/go/main/App";

export const api = {
  getState: () => App.GetState(),
  recentLogs: () => App.RecentLogs(),
  addPublisher: (req: any) => App.AddPublisher(req),
  startPublisher: (id: string) => App.StartPublisher(id),
  stopPublisher: (id: string) => App.StopPublisher(id),
  removePublisher: (id: string) => App.RemovePublisher(id),
  pausePublisher: (id: string) => App.PausePublisher(id),
  resumePublisher: (id: string) => App.ResumePublisher(id),
  setPublisherRate: (id: string, rate: number) => App.SetPublisherRate(id, rate),
  addConsumer: (req: any) => App.AddConsumer(req),
  startConsumer: (id: string) => App.StartConsumer(id),
  stopConsumer: (id: string) => App.StopConsumer(id),
  removeConsumer: (id: string) => App.RemoveConsumer(id),
  pauseConsumer: (id: string) => App.PauseConsumer(id),
  resumeConsumer: (id: string) => App.ResumeConsumer(id),
};
