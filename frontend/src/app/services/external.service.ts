import { Injectable } from '@angular/core';

@Injectable({ providedIn: 'root' })
export class ExternalService {
  // In a real app, use HttpClient to call your backend which proxies to Goodreads, IMDb, Udemy, Coursera APIs.
  async fetchBookDetails(title: string, author: string): Promise<{ description: string, image: string }> {
    // Placeholder/mock logic
    return {
      description: `Description for "${title}" by ${author} (fetched from Goodreads or fallback).`,
      image: 'https://source.unsplash.com/featured/?book'
    };
  }

  async fetchEpisodeDetails(series: string, title: string): Promise<{ description: string, image: string }> {
    return {
      description: `Description for "${series} - ${title}" (fetched from IMDb or fallback).`,
      image: 'https://source.unsplash.com/featured/?tv'
    };
  }

  async fetchCourseDetails(title: string, platform: string): Promise<{ description: string, image: string }> {
    let desc = `Description for "${title}" (fetched from ${platform} or fallback).`;
    let img = 'https://source.unsplash.com/featured/?course';
    if (platform.toLowerCase().includes('udemy')) img = 'https://source.unsplash.com/featured/?udemy';
    if (platform.toLowerCase().includes('coursera')) img = 'https://source.unsplash.com/featured/?coursera';
    return { description: desc, image: img };
  }
}