import { Output, randomString, Services } from "~templates-utils";
import { Input } from "./meta";

export function generate(input: Input): Output {
  const services: Services = [];

  services.push({
    type: "app",
    data: {
      serviceName: input.appServiceName,
      env: [
        `OTPE_PUBLIC_URL=https://$(PRIMARY_DOMAIN)`,
        `OTPE_SETUP_CODE=${randomString(32)}`,
        `OTPE_ALLOW_PRIVATE=false`,
      ].join("\n"),
      source: { type: "image", image: input.appServiceImage },
      domains: [{ host: "$(EASYPANEL_DOMAIN)", port: 8080 }],
      mounts: [{ type: "volume", name: "data", mountPath: "/data" }],
    },
  });

  return { services };
}
