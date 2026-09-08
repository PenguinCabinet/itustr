export namespace models {
	
	export class AccountInfo {
	    pubkey: string;
	    npub: string;
	    seckey: string;
	    nsec: string;
	    name: string;
	    about: string;
	    picture: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pubkey = source["pubkey"];
	        this.npub = source["npub"];
	        this.seckey = source["seckey"];
	        this.nsec = source["nsec"];
	        this.name = source["name"];
	        this.about = source["about"];
	        this.picture = source["picture"];
	    }
	}
	export class AnswerVersion {
	    referenceEventId: string;
	    eventId: string;
	    createdAt: number;
	    comment: string;
	
	    static createFrom(source: any = {}) {
	        return new AnswerVersion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.referenceEventId = source["referenceEventId"];
	        this.eventId = source["eventId"];
	        this.createdAt = source["createdAt"];
	        this.comment = source["comment"];
	    }
	}
	export class CandidateSlot {
	    kind: number;
	    address: string;
	    eventId: string;
	    author: string;
	    start: number;
	    end: number;
	    startDate: string;
	    endDate: string;
	    timeZone: string;
	    id: string;
	    label: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new CandidateSlot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.address = source["address"];
	        this.eventId = source["eventId"];
	        this.author = source["author"];
	        this.start = source["start"];
	        this.end = source["end"];
	        this.startDate = source["startDate"];
	        this.endDate = source["endDate"];
	        this.timeZone = source["timeZone"];
	        this.id = source["id"];
	        this.label = source["label"];
	        this.description = source["description"];
	    }
	}
	export class CreateScheduleRequest {
	    title: string;
	    description: string;
	    location: string;
	    slots: CandidateSlot[];
	    targetPubkeys: string[];
	    relays: string[];
	
	    static createFrom(source: any = {}) {
	        return new CreateScheduleRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.description = source["description"];
	        this.location = source["location"];
	        this.slots = this.convertValues(source["slots"], CandidateSlot);
	        this.targetPubkeys = source["targetPubkeys"];
	        this.relays = source["relays"];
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
	export class ParsedNostrID {
	    type: string;
	    hex: string;
	    kind?: number;
	    pubkey?: string;
	    relays?: string[];
	    identifier?: string;
	
	    static createFrom(source: any = {}) {
	        return new ParsedNostrID(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.hex = source["hex"];
	        this.kind = source["kind"];
	        this.pubkey = source["pubkey"];
	        this.relays = source["relays"];
	        this.identifier = source["identifier"];
	    }
	}
	export class ParticipantVote {
	    answerVersions: Record<string, AnswerVersion>;
	    publishedRelays: string[];
	    hostPubkey: string;
	    eventId: string;
	    pollId: string;
	    pubkey: string;
	    npub: string;
	    participantName: string;
	    answers: Record<string, string>;
	    comment: string;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new ParticipantVote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.answerVersions = this.convertValues(source["answerVersions"], AnswerVersion, true);
	        this.publishedRelays = source["publishedRelays"];
	        this.hostPubkey = source["hostPubkey"];
	        this.eventId = source["eventId"];
	        this.pollId = source["pollId"];
	        this.pubkey = source["pubkey"];
	        this.npub = source["npub"];
	        this.participantName = source["participantName"];
	        this.answers = source["answers"];
	        this.comment = source["comment"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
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
	export class RelayInfo {
	    url: string;
	    enabled: boolean;
	    status: string;
	    latencyMs: number;
	
	    static createFrom(source: any = {}) {
	        return new RelayInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.enabled = source["enabled"];
	        this.status = source["status"];
	        this.latencyMs = source["latencyMs"];
	    }
	}
	export class Schedule {
	    kind: number;
	    protocol: string;
	    encrypted: boolean;
	    pollId: string;
	    eventId: string;
	    nevent: string;
	    naddr: string;
	    hostPubkey: string;
	    hostNpub: string;
	    hostName: string;
	    title: string;
	    description: string;
	    location: string;
	    deadline: number;
	    slots: CandidateSlot[];
	    targetPubkeys: string[];
	    createdAt: number;
	    relays: string[];
	
	    static createFrom(source: any = {}) {
	        return new Schedule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.protocol = source["protocol"];
	        this.encrypted = source["encrypted"];
	        this.pollId = source["pollId"];
	        this.eventId = source["eventId"];
	        this.nevent = source["nevent"];
	        this.naddr = source["naddr"];
	        this.hostPubkey = source["hostPubkey"];
	        this.hostNpub = source["hostNpub"];
	        this.hostName = source["hostName"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.location = source["location"];
	        this.deadline = source["deadline"];
	        this.slots = this.convertValues(source["slots"], CandidateSlot);
	        this.targetPubkeys = source["targetPubkeys"];
	        this.createdAt = source["createdAt"];
	        this.relays = source["relays"];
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
	export class ScheduleSummary {
	    naddr: string;
	    pollId: string;
	    eventId: string;
	    title: string;
	    hostName: string;
	    hostNpub: string;
	    isHost: boolean;
	    slotCount: number;
	    voteCount: number;
	    createdAt: number;
	    myAnswerVote?: string;
	
	    static createFrom(source: any = {}) {
	        return new ScheduleSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.naddr = source["naddr"];
	        this.pollId = source["pollId"];
	        this.eventId = source["eventId"];
	        this.title = source["title"];
	        this.hostName = source["hostName"];
	        this.hostNpub = source["hostNpub"];
	        this.isHost = source["isHost"];
	        this.slotCount = source["slotCount"];
	        this.voteCount = source["voteCount"];
	        this.createdAt = source["createdAt"];
	        this.myAnswerVote = source["myAnswerVote"];
	    }
	}
	export class SlotSummary {
	    slotId: string;
	    yesCount: number;
	    maybeCount: number;
	    noCount: number;
	    score: number;
	    voterNames: string[];
	
	    static createFrom(source: any = {}) {
	        return new SlotSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.slotId = source["slotId"];
	        this.yesCount = source["yesCount"];
	        this.maybeCount = source["maybeCount"];
	        this.noCount = source["noCount"];
	        this.score = source["score"];
	        this.voterNames = source["voterNames"];
	    }
	}
	export class ScheduleWithVotes {
	    syncWarning: string;
	    schedule: Schedule;
	    votes: ParticipantVote[];
	    summaries: SlotSummary[];
	    bestSlots: string[];
	
	    static createFrom(source: any = {}) {
	        return new ScheduleWithVotes(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.syncWarning = source["syncWarning"];
	        this.schedule = this.convertValues(source["schedule"], Schedule);
	        this.votes = this.convertValues(source["votes"], ParticipantVote);
	        this.summaries = this.convertValues(source["summaries"], SlotSummary);
	        this.bestSlots = source["bestSlots"];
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
	
	export class SubmitVoteRequest {
	    pollId: string;
	    hostPubkey: string;
	    pollEventId: string;
	    participantName: string;
	    answers: Record<string, string>;
	    comment: string;
	    relays: string[];
	
	    static createFrom(source: any = {}) {
	        return new SubmitVoteRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pollId = source["pollId"];
	        this.hostPubkey = source["hostPubkey"];
	        this.pollEventId = source["pollEventId"];
	        this.participantName = source["participantName"];
	        this.answers = source["answers"];
	        this.comment = source["comment"];
	        this.relays = source["relays"];
	    }
	}

}

