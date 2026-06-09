export namespace logging {
	
	export class Entry {
	    // Go type: time
	    time: any;
	    level: string;
	    component: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = this.convertValues(source["time"], null);
	        this.level = source["level"];
	        this.component = source["component"];
	        this.message = source["message"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace main {
	
	export class ConnInput {
	    host: string;
	    vpn: string;
	    username: string;
	    password: string;
	    clientName: string;
	
	    static createFrom(source: any = {}) {
	        return new ConnInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host = source["host"];
	        this.vpn = source["vpn"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.clientName = source["clientName"];
	    }
	}
	export class AddConsumerRequest {
	    conn: ConnInput;
	    name: string;
	    topic: string;
	
	    static createFrom(source: any = {}) {
	        return new AddConsumerRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.conn = this.convertValues(source["conn"], ConnInput);
	        this.name = source["name"];
	        this.topic = source["topic"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AddPublisherRequest {
	    conn: ConnInput;
	    name: string;
	    topic: string;
	    mode: string;
	    rateMsgsPerSec: number;
	    fixedPayload: string;
	    minSize: number;
	    maxSize: number;
	
	    static createFrom(source: any = {}) {
	        return new AddPublisherRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.conn = this.convertValues(source["conn"], ConnInput);
	        this.name = source["name"];
	        this.topic = source["topic"];
	        this.mode = source["mode"];
	        this.rateMsgsPerSec = source["rateMsgsPerSec"];
	        this.fixedPayload = source["fixedPayload"];
	        this.minSize = source["minSize"];
	        this.maxSize = source["maxSize"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class GlobalState {
	    totalSent: number;
	    totalRecv: number;
	    bytesSent: number;
	    bytesRecv: number;
	    activePublishers: number;
	    activeConsumers: number;
	    totalErrors: number;
	    aggRate: number;
	    uptimeSec: number;
	
	    static createFrom(source: any = {}) {
	        return new GlobalState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalSent = source["totalSent"];
	        this.totalRecv = source["totalRecv"];
	        this.bytesSent = source["bytesSent"];
	        this.bytesRecv = source["bytesRecv"];
	        this.activePublishers = source["activePublishers"];
	        this.activeConsumers = source["activeConsumers"];
	        this.totalErrors = source["totalErrors"];
	        this.aggRate = source["aggRate"];
	        this.uptimeSec = source["uptimeSec"];
	    }
	}
	export class InstanceState {
	    id: string;
	    name: string;
	    role: string;
	    state: string;
	    mode: string;
	    topic: string;
	    configRate: number;
	    msgs: number;
	    bytes: number;
	    errors: number;
	    currentRate: number;
	    uptimeSec: number;
	
	    static createFrom(source: any = {}) {
	        return new InstanceState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.role = source["role"];
	        this.state = source["state"];
	        this.mode = source["mode"];
	        this.topic = source["topic"];
	        this.configRate = source["configRate"];
	        this.msgs = source["msgs"];
	        this.bytes = source["bytes"];
	        this.errors = source["errors"];
	        this.currentRate = source["currentRate"];
	        this.uptimeSec = source["uptimeSec"];
	    }
	}
	export class DashboardState {
	    publishers: InstanceState[];
	    consumers: InstanceState[];
	    global: GlobalState;
	
	    static createFrom(source: any = {}) {
	        return new DashboardState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.publishers = this.convertValues(source["publishers"], InstanceState);
	        this.consumers = this.convertValues(source["consumers"], InstanceState);
	        this.global = this.convertValues(source["global"], GlobalState);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	

}

