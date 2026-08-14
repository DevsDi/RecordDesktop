export namespace capture {
	
	export class Device {
	    id: string;
	    name: string;
	    type: string;
	    description: string;
	    is_default: boolean;
	    alternate_name: string;
	    width?: number;
	    height?: number;
	    is_loopback: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Device(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.description = source["description"];
	        this.is_default = source["is_default"];
	        this.alternate_name = source["alternate_name"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.is_loopback = source["is_loopback"];
	    }
	}
	export class DeviceList {
	    screens: Device[];
	    windows: Device[];
	    audio_inputs: Device[];
	    audio_outputs: Device[];
	
	    static createFrom(source: any = {}) {
	        return new DeviceList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.screens = this.convertValues(source["screens"], Device);
	        this.windows = this.convertValues(source["windows"], Device);
	        this.audio_inputs = this.convertValues(source["audio_inputs"], Device);
	        this.audio_outputs = this.convertValues(source["audio_outputs"], Device);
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
	export class ScreenshotResult {
	    base64Image: string;
	    width: number;
	    height: number;
	
	    static createFrom(source: any = {}) {
	        return new ScreenshotResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.base64Image = source["base64Image"];
	        this.width = source["width"];
	        this.height = source["height"];
	    }
	}

}

export namespace ffmpeg {
	
	export class EncoderInfo {
	    name: string;
	    displayName: string;
	    type: string;
	    codec: string;
	    available: boolean;
	    hardware: boolean;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new EncoderInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.displayName = source["displayName"];
	        this.type = source["type"];
	        this.codec = source["codec"];
	        this.available = source["available"];
	        this.hardware = source["hardware"];
	        this.description = source["description"];
	    }
	}
	export class FFmpegInfo {
	    Path: string;
	    Version: string;
	
	    static createFrom(source: any = {}) {
	        return new FFmpegInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Path = source["Path"];
	        this.Version = source["Version"];
	    }
	}

}

export namespace main {
	
	export class HealthCheckResponse {
	    status: string;
	    ffmpegOk: boolean;
	    diskSpaceMb: number;
	    recordingState: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new HealthCheckResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.ffmpegOk = source["ffmpegOk"];
	        this.diskSpaceMb = source["diskSpaceMb"];
	        this.recordingState = source["recordingState"];
	        this.error = source["error"];
	    }
	}
	export class HotkeyErrorInfo {
	    action: string;
	    hotkey: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new HotkeyErrorInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action = source["action"];
	        this.hotkey = source["hotkey"];
	        this.error = source["error"];
	    }
	}
	export class RecordingRequest {
	    fps: number;
	    format: string;
	    screenDevice: string;
	    audioInput: string;
	    audioOutput: string;
	    captureMode: string;
	    windowTitle: string;
	    regionX: number;
	    regionY: number;
	    regionWidth: number;
	    regionHeight: number;
	
	    static createFrom(source: any = {}) {
	        return new RecordingRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fps = source["fps"];
	        this.format = source["format"];
	        this.screenDevice = source["screenDevice"];
	        this.audioInput = source["audioInput"];
	        this.audioOutput = source["audioOutput"];
	        this.captureMode = source["captureMode"];
	        this.windowTitle = source["windowTitle"];
	        this.regionX = source["regionX"];
	        this.regionY = source["regionY"];
	        this.regionWidth = source["regionWidth"];
	        this.regionHeight = source["regionHeight"];
	    }
	}

}

export namespace recording {
	
	export class OutputFileInfo {
	    fileName: string;
	    filePath: string;
	    fileSize: number;
	    format: string;
	    // Go type: time
	    createdAt: any;
	    duration: string;
	    isAvailable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OutputFileInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.filePath = source["filePath"];
	        this.fileSize = source["fileSize"];
	        this.format = source["format"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.duration = source["duration"];
	        this.isAvailable = source["isAvailable"];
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
	export class RecordingInfo {
	    state: string;
	    // Go type: time
	    startTime: any;
	    duration: string;
	    frame: number;
	    fps: number;
	    bitrate: number;
	    size: number;
	    speed: number;
	    outputPath: string;
	    format: string;
	
	    static createFrom(source: any = {}) {
	        return new RecordingInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.startTime = this.convertValues(source["startTime"], null);
	        this.duration = source["duration"];
	        this.frame = source["frame"];
	        this.fps = source["fps"];
	        this.bitrate = source["bitrate"];
	        this.size = source["size"];
	        this.speed = source["speed"];
	        this.outputPath = source["outputPath"];
	        this.format = source["format"];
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

export namespace settings {
	
	export class OutputSettings {
	    outputDir: string;
	    fileNameTemplate: string;
	    format: string;
	    splitByTime: number;
	    splitBySize: number;
	    maxDiskSpace: number;
	
	    static createFrom(source: any = {}) {
	        return new OutputSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.outputDir = source["outputDir"];
	        this.fileNameTemplate = source["fileNameTemplate"];
	        this.format = source["format"];
	        this.splitByTime = source["splitByTime"];
	        this.splitBySize = source["splitBySize"];
	        this.maxDiskSpace = source["maxDiskSpace"];
	    }
	}
	export class GeneralSettings {
	    language: string;
	    theme: string;
	    autoStart: boolean;
	    minimizeOnStart: boolean;
	    minimizeToTray: boolean;
	    showNotifications: boolean;
	    checkUpdates: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GeneralSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.theme = source["theme"];
	        this.autoStart = source["autoStart"];
	        this.minimizeOnStart = source["minimizeOnStart"];
	        this.minimizeToTray = source["minimizeToTray"];
	        this.showNotifications = source["showNotifications"];
	        this.checkUpdates = source["checkUpdates"];
	    }
	}
	export class HotkeySettings {
	    startStop: string;
	    pauseResume: string;
	    screenshot: string;
	    togglePanel: string;
	
	    static createFrom(source: any = {}) {
	        return new HotkeySettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.startStop = source["startStop"];
	        this.pauseResume = source["pauseResume"];
	        this.screenshot = source["screenshot"];
	        this.togglePanel = source["togglePanel"];
	    }
	}
	export class VideoSettings {
	    encoder: string;
	    width: number;
	    height: number;
	    bitrate: string;
	    keyframeInterval: number;
	    preset: string;
	    crf: number;
	    pixelFormat: string;
	
	    static createFrom(source: any = {}) {
	        return new VideoSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.encoder = source["encoder"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.bitrate = source["bitrate"];
	        this.keyframeInterval = source["keyframeInterval"];
	        this.preset = source["preset"];
	        this.crf = source["crf"];
	        this.pixelFormat = source["pixelFormat"];
	    }
	}
	export class AudioSettings {
	    systemAudioDevice: string;
	    microphoneDevice: string;
	    systemAudioVolume: number;
	    microphoneVolume: number;
	    encoder: string;
	    bitrate: string;
	    sampleRate: number;
	    channels: number;
	
	    static createFrom(source: any = {}) {
	        return new AudioSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.systemAudioDevice = source["systemAudioDevice"];
	        this.microphoneDevice = source["microphoneDevice"];
	        this.systemAudioVolume = source["systemAudioVolume"];
	        this.microphoneVolume = source["microphoneVolume"];
	        this.encoder = source["encoder"];
	        this.bitrate = source["bitrate"];
	        this.sampleRate = source["sampleRate"];
	        this.channels = source["channels"];
	    }
	}
	export class MouseHighlightSettings {
	    enabled: boolean;
	    color: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new MouseHighlightSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.color = source["color"];
	        this.size = source["size"];
	    }
	}
	export class RecordingSettings {
	    mode: string;
	    frameRate: number;
	    captureCursor: boolean;
	    captureSystemAudio: boolean;
	    captureMicrophone: boolean;
	    countdown: number;
	    autoStopMinutes: number;
	    mouseHighlight: MouseHighlightSettings;
	
	    static createFrom(source: any = {}) {
	        return new RecordingSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.frameRate = source["frameRate"];
	        this.captureCursor = source["captureCursor"];
	        this.captureSystemAudio = source["captureSystemAudio"];
	        this.captureMicrophone = source["captureMicrophone"];
	        this.countdown = source["countdown"];
	        this.autoStopMinutes = source["autoStopMinutes"];
	        this.mouseHighlight = this.convertValues(source["mouseHighlight"], MouseHighlightSettings);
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
	export class AppSettings {
	    recording: RecordingSettings;
	    audio: AudioSettings;
	    video: VideoSettings;
	    hotkey: HotkeySettings;
	    general: GeneralSettings;
	    output: OutputSettings;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.recording = this.convertValues(source["recording"], RecordingSettings);
	        this.audio = this.convertValues(source["audio"], AudioSettings);
	        this.video = this.convertValues(source["video"], VideoSettings);
	        this.hotkey = this.convertValues(source["hotkey"], HotkeySettings);
	        this.general = this.convertValues(source["general"], GeneralSettings);
	        this.output = this.convertValues(source["output"], OutputSettings);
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

